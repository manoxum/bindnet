package native

import (
	"os"
	"syscall"
)

func ownLike(path, reference string) error {
	info, err := os.Stat(reference)
	if err != nil {
		return err
	}
	owner := info.Sys().(*syscall.Stat_t)
	return os.Chown(path, int(owner.Uid), int(owner.Gid))
}
