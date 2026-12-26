//go:build linux

package native

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// As que o Docker dá a um contentor normal.
var defaultCapabilities = []string{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FSETID", "CAP_FOWNER", "CAP_NET_RAW", "CAP_SETGID", "CAP_SETUID",
	"CAP_SETFCAP", "CAP_SETPCAP", "CAP_NET_BIND_SERVICE", "CAP_SYS_CHROOT", "CAP_KILL", "CAP_AUDIT_WRITE"}

// mounts liga os volumes nos mesmos caminhos e devolve os que aceitam escrita.
func (g Generator) mounts(name string, service Service, add func(string, ...any)) []string {
	var writable []string
	for _, volume := range service.Volumes {
		source := Expand(volume.Source, g.Env)
		if !filepath.IsAbs(source) {
			source = volumeDir(source)
		}
		key := "BindPaths"
		if volume.ReadOnly {
			key = "BindReadOnlyPaths"
		} else {
			writable = append(writable, volume.Target)
		}
		add("%s=%s:%s", key, escape(source), volume.Target)
	}
	if name == "worker" {
		add("BindPaths=%s/tunnels:%s/tunnels", ConfigDir, ConfigDir)
	}
	for _, path := range service.Tmpfs {
		add("TemporaryFileSystem=%s", path)
		writable = append(writable, path)
	}
	return writable
}

func confine(service Service, writable []string, add func(string, ...any)) {
	// O limite normal do Docker: o create_ap percorre todos os descritores até ao limite a cada chamada.
	add("Slice=bindnet.slice\nLimitNOFILE=1024:524288")
	if service.MemLimit != "" {
		add("MemoryMax=%s", strings.ToUpper(service.MemLimit))
	}
	if service.PidsLimit > 0 {
		add("TasksMax=%d", service.PidsLimit)
	}
	if !slices.Contains(service.Tmpfs, "/tmp") {
		add("PrivateTmp=yes")
	}
	if service.Privileged {
		return
	}
	capabilities := map[string]bool{}
	if !slices.Contains(service.CapDrop, "ALL") {
		for _, capability := range defaultCapabilities {
			capabilities[capability] = true
		}
	}
	for _, capability := range service.CapAdd {
		capabilities["CAP_"+strings.TrimPrefix(capability, "CAP_")] = true
	}
	add("CapabilityBoundingSet=%s", strings.Join(slices.Sorted(maps.Keys(capabilities)), " "))
	add("ProtectKernelTunables=yes\nProtectKernelModules=yes\nProtectControlGroups=yes\nRestrictSUIDSGID=no")
	if len(service.Devices) == 0 {
		add("PrivateDevices=yes")
	} else {
		add("DevicePolicy=closed")
		for _, device := range service.Devices {
			add("DeviceAllow=%s rwm", device.Source)
		}
	}
	if slices.Contains(service.SecurityOpt, "no-new-privileges:true") {
		add("NoNewPrivileges=yes")
	}
	if service.ReadOnly {
		add("ProtectSystem=strict\nReadWritePaths=%s", strings.Join(writable, " "))
	}
}
