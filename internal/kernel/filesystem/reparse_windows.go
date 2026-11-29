
package filesystem

import (
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

func hasReparsePoint(info os.FileInfo) bool {
	if info == nil {
		return false
	}
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func effectiveWorkspaceMode(requested uint32, isDir bool) uint32 {
	if isDir {
		return 0777
	}
	if requested&0200 == 0 {
		return 0444
	}
	return 0666
}

func secureEvidencePath(path string, isDir bool) error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sidText := user.User.Sid.String()

	sddl := "D:PAI(A;;FA;;;" + sidText + ")"
	if isDir {
		sddl = "D:PAI(A;OICI;FA;;;" + sidText + ")"
	}
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	dacl, _, err := descriptor.DACL()
	if err != nil {
		return err
	}
	owner, err := windows.StringToSid(sidText)
	if err != nil {
		return err
	}

	securityInfo := windows.SECURITY_INFORMATION(
		windows.OWNER_SECURITY_INFORMATION |
			windows.DACL_SECURITY_INFORMATION |
			windows.PROTECTED_DACL_SECURITY_INFORMATION,
	)
	return windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		securityInfo,
		owner,
		nil,
		dacl,
		nil,
	)
}

func syncEvidenceDir(string) error { return nil }
