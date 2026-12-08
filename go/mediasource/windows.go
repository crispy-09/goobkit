//go:build windows

package mediasource

// Windows: written from the contract and cross-compiled; NOT RUN. Everything here is untried.

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// sun_path on Windows (UNIX_PATH_MAX in afunix.h): 108 bytes with the terminating zero.
const sunPathSize = 108

// OwnIdentity has no meaning on Windows here: signatures aren't checked (contract, check 2 is macOS only).
func OwnIdentity() (identifier, team string) { return "", "" }

// OwnSigner has no meaning on Windows either: the zero Signer.
func OwnSigner() Signer { return Signer{} }

func ownSID() (*windows.SID, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return u.User.Sid.Copy()
}

// runtimeFolder: %LOCALAPPDATA%\Goob\run\, from the known folder rather than the environment, each level created
// with a protected DACL granting full control to the user's own SID alone.
func runtimeFolder() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", ErrFolderUnusable
	}
	sid, err := ownSID()
	if err != nil {
		return "", ErrFolderUnusable
	}
	goob := filepath.Join(base, "Goob")
	run := filepath.Join(goob, "run")
	for _, dir := range []string{goob, run} {
		if err := makePrivateDir(dir, sid); err != nil {
			return "", ErrFolderUnusable
		}
	}
	if err := checkPrivateDir(run, sid); err != nil {
		return "", err
	}
	return run, nil
}

func makePrivateDir(dir string, sid *windows.SID) error {
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + sid.String() + ")")
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	if err := windows.CreateDirectory(p, &sa); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}
	return nil
}

// checkPrivateDir: owned by the user's SID; a protected DACL with no entry for any other SID; not a reparse point.
func checkPrivateDir(dir string, sid *windows.SID) error {
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return ErrFolderUnusable
	}
	sd, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return ErrFolderUnusable
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !owner.Equals(sid) {
		return ErrFolderUnusable
	}
	ctl, _, err := sd.Control()
	if err != nil || ctl&windows.SE_DACL_PROTECTED == 0 {
		return ErrFolderUnusable
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil {
		return ErrFolderUnusable
	}
	for i := uint32(0); i < uint32(acl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil {
			return ErrFolderUnusable
		}
		aceSID := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !aceSID.Equals(sid) {
			return ErrFolderUnusable
		}
	}
	return nil
}

func ensureFolder(dir string) (string, error) {
	sid, err := ownSID()
	if err != nil {
		return "", ErrFolderUnusable
	}
	if err := makePrivateDir(dir, sid); err != nil {
		return "", ErrFolderUnusable
	}
	return dir, checkPrivateDir(dir, sid)
}

// lockFile: LockFileEx, exclusive and failing at once when held. The system drops it when the process ends.
func lockFile(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	ol := new(windows.Overlapped)
	err = windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, ol)
	if err != nil {
		f.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, ErrRunning
		}
		return nil, err
	}
	return func() { windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, ol); f.Close() }, nil
}

// SIO_AF_UNIX_GETPEERPID = _WSAIOR(IOC_VENDOR, 256) from afunix.h.
const sioAfUnixGetPeerPID = 0x40000000 | 0x18000000 | 256

// sameUserFD: the peer's process id from SIO_AF_UNIX_GETPEERPID, its process opened at once (the check is made
// against that handle), and its token's user SID compared with this process's.
func sameUserFD(fd uintptr) bool {
	var pid uint32
	var n uint32
	if err := windows.WSAIoctl(windows.Handle(fd), sioAfUnixGetPeerPID, nil, 0, (*byte)(unsafe.Pointer(&pid)),
		uint32(unsafe.Sizeof(pid)), &n, nil, 0); err != nil || pid == 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var tok windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &tok); err != nil {
		return false
	}
	defer tok.Close()
	u, err := tok.GetTokenUser()
	if err != nil {
		return false
	}
	me, err := ownSID()
	return err == nil && u.User.Sid.Equals(me)
}

type systemChecker struct{}

func (systemChecker) Ready() error { return nil }

func (systemChecker) Check(c *net.UnixConn, _ []string) (Peer, error) {
	return sameUser{}.Check(c, nil)
}
