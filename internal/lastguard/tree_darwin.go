package lastguard

import "golang.org/x/sys/unix"

// AT_SYMLINK_NOFOLLOW_ANY of <sys/fcntl.h>, which x/sys does not have.
const atSymlinkNofollowAny = 0x0800

// grantDir gives the owner the rights on name if it is a directory in parent, also one that cannot be opened.
func grantDir(parent int, name string) {
	var st unix.Stat_t
	if unix.Fstatat(parent, name, &st, unix.AT_SYMLINK_NOFOLLOW) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&0o700 == 0o700 {
		return
	}
	_ = chmodDir(parent, name, uint32(st.Mode)&0o777|0o700)
}

// chmodDir changes the mode of name only if it is a directory at the time of the change, which the look before it does
// not say: the kernel takes a name that ends in a slash only for a directory, and with AT_SYMLINK_NOFOLLOW_ANY it
// refuses a link rather than following it.
func chmodDir(parent int, name string, mode uint32) error {
	return unix.Fchmodat(parent, name+"/", mode, atSymlinkNofollowAny)
}
