package lastguard

import (
	"strconv"

	"golang.org/x/sys/unix"
)

// grantDir gives the owner the rights on name if it is a directory in parent, also one that cannot be read: an O_PATH
// descriptor needs no right on what it names. It is of the directory itself (O_NOFOLLOW, O_DIRECTORY), and the change
// is made to what it holds, whatever the name stands for by then (fchmod takes no O_PATH descriptor, so through /proc).
func grantDir(parent int, name string) {
	fd, err := unix.Openat(parent, name, unix.O_PATH|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&0o700 == 0o700 {
		return
	}
	_ = unix.Chmod("/proc/self/fd/"+strconv.Itoa(fd), st.Mode&0o777|0o700)
}
