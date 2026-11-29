
package journal

import "golang.org/x/sys/windows"

func securePath(path string, isDir bool) error {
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

func syncParentDir(string) error { return nil }
