package model

import (
	"errors"
)

// ErrNotFound indica emparelhamento inexistente.
var ErrNotFound = errors.New("emparelhamento não encontrado")

// ErrConflict indica uma acao que o estado atual nao permite.
var ErrConflict = errors.New("o estado atual do emparelhamento não permite esta ação")

// NoticePending marca um fim que ainda nao chegou ao outro lado.
const NoticePending = "aviso ao outro Bindnet pendente: "

// ErrNotLive diz que o emparelhamento nao existe, nao esta ativo ou expirou.
var ErrNotLive = errors.New("emparelhamento inexistente, inativo ou expirado")

// ErrMeshOff: o modo da malha deste no nao deixa os outros usarem nada dele.
var ErrMeshOff = errors.New("este Bindnet não está a enviar serviços (modo da malha)")

// ErrOfferAll: oferecer tudo so vale para celulares.
var ErrOfferAll = errors.New("só um celular pode receber todos os serviços deste computador")
