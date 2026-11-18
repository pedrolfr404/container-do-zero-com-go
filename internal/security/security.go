package security

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

// aplica as restricoes de seguranca (capabilities, no_new_privs e seccomp) no processo atual
func Apply() error {
	if err := dropCapabilities(); err != nil {
		return fmt.Errorf("erro ao fazer drop de capabilities: %w", err)
	}

	if err := enableNoNewPrivs(); err != nil {
		return fmt.Errorf("erro ao travar ganho de privilegios: %w", err)
	}

	if err := applySeccomp(); err != nil {
		return fmt.Errorf("erro ao ativar filtro seccomp: %w", err)
	}

	return nil
}

func dropCapabilities() error {
	// limpa o bounding set (0..40 cobre as capabilities atuais do kernel)
	for capNum := 0; capNum <= 40; capNum++ {
		err := unix.Prctl(unix.PR_CAPBSET_DROP, uintptr(capNum), 0, 0, 0)
		if err != nil && err != unix.EINVAL {
			return fmt.Errorf("PR_CAPBSET_DROP (%d): %w", capNum, err)
		}
	}

	// zera os sets effective, permitted e inheritable
	hdr := unix.CapUserHeader{
		Version: unix.LINUX_CAPABILITY_VERSION_3,
		Pid:     0,
	}
	var data [2]unix.CapUserData

	if err := unix.Capset(&hdr, &data[0]); err != nil {
		return fmt.Errorf("capset: %w", err)
	}

	return nil
}

// necessario para evitar escalacao via SUID e permitir seccomp sem CAP_SYS_ADMIN
func enableNoNewPrivs() error {
	return unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0)
}

type seccompRule struct {
	syscallNr uint32
	action    uint32
}

const (
	// valores de <linux/seccomp.h>
	seccompRetKillProcess = 0x80000000
	seccompRetErrno       = 0x00050000
	seccompRetAllow       = 0x7fff0000
)

// instala filtro seccomp no kernel bloqueando syscalls perigosas
func applySeccomp() error {
	denyErrno := uint32(seccompRetErrno) | uint32(unix.EPERM)
	killProcess := uint32(seccompRetKillProcess)

	rules := []seccompRule{
		{unix.SYS_PTRACE, denyErrno},
		{unix.SYS_MOUNT, denyErrno},
		{unix.SYS_UMOUNT2, denyErrno},
		{unix.SYS_REBOOT, denyErrno},
		{unix.SYS_KEXEC_LOAD, denyErrno},
		{unix.SYS_INIT_MODULE, denyErrno},
		{unix.SYS_FINIT_MODULE, denyErrno},
		{unix.SYS_DELETE_MODULE, denyErrno},
		{unix.SYS_SWAPON, denyErrno},
		{unix.SYS_SWAPOFF, denyErrno},
		{unix.SYS_BPF, denyErrno},

		// mata o processo imediatamente se tentar alterar permissoes
		{unix.SYS_CHMOD, killProcess},
		{unix.SYS_FCHMOD, killProcess},
		{unix.SYS_FCHMODAT, killProcess},
	}

	// carrega o numero da syscall (offset 0 da struct seccomp_data)
	filter := []unix.SockFilter{
		{Code: unix.BPF_LD | unix.BPF_W | unix.BPF_ABS, K: 0},
	}

	for _, r := range rules {
		filter = append(filter,
			unix.SockFilter{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jt: 0, Jf: 1, K: r.syscallNr},
			unix.SockFilter{Code: unix.BPF_RET | unix.BPF_K, K: r.action},
		)
	}

	// default: permite o restante
	filter = append(filter,
		unix.SockFilter{Code: unix.BPF_RET | unix.BPF_K, K: seccompRetAllow},
	)

	prog := unix.SockFprog{
		Len:    uint16(len(filter)),
		Filter: &filter[0],
	}

	return unix.Prctl(unix.PR_SET_SECCOMP, unix.SECCOMP_MODE_FILTER, uintptr(unsafe.Pointer(&prog)), 0, 0)
}
