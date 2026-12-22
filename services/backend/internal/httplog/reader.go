package httplog

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"
)

// Request e uma linha do log, ja normalizada para o painel.
type Request struct {
	Time       string  `json:"time"`
	Client     string  `json:"client"`
	Scheme     string  `json:"scheme"`
	Host       string  `json:"host"`
	Method     string  `json:"method"`
	URI        string  `json:"uri"`
	Status     int     `json:"status"`
	Bytes      int64   `json:"bytes"`
	DurationMs float64 `json:"durationMs"`
	UpstreamMs float64 `json:"upstreamMs"`
	Upstream   string  `json:"upstream"`
	Referer    string  `json:"referer"`
	UserAgent  string  `json:"userAgent"`
}

type rawLine struct {
	T, C, Sch, H, M, U, S, B, Rt, Ut, Up, R, A string
}

// Filter limita o que se devolve; vazio = tudo.
type Filter struct {
	Host   string
	Query  string // substring do URI
	Status string // "2xx", "4xx", "5xx", "err" (>=400) ou vazio
}

func (f Filter) match(r Request) bool {
	if f.Host != "" && !strings.EqualFold(r.Host, f.Host) {
		return false
	}
	if f.Query != "" && !strings.Contains(strings.ToLower(r.URI), strings.ToLower(f.Query)) {
		return false
	}
	switch f.Status {
	case "2xx", "3xx", "4xx", "5xx":
		return strconv.Itoa(r.Status/100) == f.Status[:1]
	case "err":
		return r.Status >= 400
	}
	return true
}

// maxScanBytes: no primeiro pedido (cursor 0), so le o fim do ficheiro.
const maxScanBytes = 2 << 20

// Read devolve os pedidos a partir do cursor (offset no ficheiro) e o novo
// cursor. Cursor alem do fim (ficheiro truncado) recomeca do inicio.
func (s *Service) Read(cursor int64, filter Filter, limit int) ([]Request, int64, error) {
	s.enforceLimit()
	file, err := os.Open(s.logPath())
	if os.IsNotExist(err) {
		return []Request{}, 0, nil
	}
	if err != nil {
		return nil, cursor, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, cursor, err
	}
	size := info.Size()
	if cursor > size || cursor < 0 {
		cursor = 0
	}
	start := cursor
	if cursor == 0 && size > maxScanBytes {
		start = size - maxScanBytes
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return nil, cursor, err
	}
	requests := []Request{}
	reader := bufio.NewReaderSize(io.LimitReader(file, size-start), 64<<10)
	read := start
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break // linha incompleta: fica para o proximo pedido
		}
		read += int64(len(line))
		if r, ok := parseLine(line); ok && filter.match(r) {
			requests = append(requests, r)
		}
	}
	if len(requests) > limit {
		requests = requests[len(requests)-limit:]
	}
	return requests, read, nil
}

func parseLine(line []byte) (Request, bool) {
	var raw rawLine
	if err := json.Unmarshal(line, &raw); err != nil || raw.M == "" {
		return Request{}, false
	}
	status, _ := strconv.Atoi(raw.S)
	size, _ := strconv.ParseInt(raw.B, 10, 64)
	return Request{
		Time: raw.T, Client: raw.C, Scheme: raw.Sch, Host: raw.H, Method: raw.M, URI: raw.U, Status: status,
		Bytes: size, DurationMs: seconds(raw.Rt), UpstreamMs: seconds(lastValue(raw.Ut)), Upstream: lastValue(raw.Up),
		Referer: raw.R, UserAgent: raw.A,
	}, true
}

// lastValue: com retries ou redirecionamentos internos o nginx junta
// valores ("a, b" e "a : b"); interessa o ultimo.
func lastValue(v string) string {
	for _, sep := range []string{" : ", ", "} {
		if i := strings.LastIndex(v, sep); i >= 0 {
			v = v[i+len(sep):]
		}
	}
	return strings.TrimSpace(v)
}

func seconds(v string) float64 {
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f * 1000
}
