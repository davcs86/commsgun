//go:build linux && amd64

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The API's clocks. Go reads the time through the vDSO, which no filter sees, so the API is started with its vDSO
// hidden (AT_SYSINFO_EHDR turned into AT_IGNORE while ptrace holds it at exec) and Go falls back to the
// clock_gettime system call. A seccomp filter installed just before exec hands every clock_gettime of
// CLOCK_REALTIME or CLOCK_MONOTONIC to this process (SECCOMP_RET_USER_NOTIF), which writes the clock's fake value
// into the caller's timespec at once. Every other system call runs as usual.
//
// CLOCK_REALTIME is the recorder's clock.Fake: T0, moved only by advance_ms. CLOCK_MONOTONIC, which Go's timers
// and tickers run on, stands still too, so the worker's and the poller's one-second tickers fire only when
// TickWorker moves it by one tick: the worker runs exactly when the recorder ran Worker.Tick, and never between.
// No read is ever kept waiting: Go makes these system calls without giving up its P, so a waiting read would stall
// every stop-the-world, garbage collection included.

const (
	childArg = "-exec-under-fake-clock"

	auditArchX8664  = 0xc000003e
	sysClockGettime = 228
	sysSeccomp      = 317
	clockRealtime   = 0
	clockMonotonic  = 1

	seccompSetModeFilter     = 1
	seccompFlagNewListener   = 1 << 3
	seccompRetAllow          = 0x7fff0000
	seccompRetUserNotif      = 0x7fc00000
	seccompIoctlNotifRecv    = 0xc0502100 // _IOWR('!', 0, struct seccomp_notif)
	seccompIoctlNotifSend    = 0xc0182101 // _IOWR('!', 1, struct seccomp_notif_resp)
	prSetNoNewPrivs          = 38
	atNull, atIgnore, atVDSO = 0, 1, 33
	pollIn, pollErr, pollHup = 0x1, 0x8, 0x10
	pollNval                 = 0x20
	pollTimeoutMS            = 100
)

type seccompData struct {
	Nr   int32
	Arch uint32
	IP   uint64
	Args [6]uint64
}

type seccompNotif struct {
	ID    uint64
	Pid   uint32
	Flags uint32
	Data  seccompData
}

type seccompNotifResp struct {
	ID    uint64
	Val   int64
	Error int32
	Flags uint32
}

type pollFd struct {
	fd      int32
	events  int16
	revents int16
}

// execUnderFakeClock runs in the child: it installs the filter, hands the listener to the parent on fd 3 and execs
// the API in its place. init has locked this goroutine to the main thread, which is the thread the filter is on.
func execUnderFakeClock(path string) {
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "image-replay child:", err)
		os.Exit(127)
	}
	if _, _, e := syscall.RawSyscall6(syscall.SYS_PRCTL, prSetNoNewPrivs, 1, 0, 0, 0, 0); e != 0 {
		fail(fmt.Errorf("PR_SET_NO_NEW_PRIVS: %w", e))
	}
	filter := []syscall.SockFilter{
		{Code: syscall.BPF_LD | syscall.BPF_W | syscall.BPF_ABS, K: 4}, // arch
		{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, Jt: 0, Jf: 6, K: auditArchX8664},
		{Code: syscall.BPF_LD | syscall.BPF_W | syscall.BPF_ABS, K: 0}, // nr
		{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, Jt: 0, Jf: 4, K: sysClockGettime},
		{Code: syscall.BPF_LD | syscall.BPF_W | syscall.BPF_ABS, K: 16}, // args[0], low word
		{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, Jt: 1, Jf: 0, K: clockRealtime},
		{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, Jt: 0, Jf: 1, K: clockMonotonic},
		{Code: syscall.BPF_RET | syscall.BPF_K, K: seccompRetUserNotif},
		{Code: syscall.BPF_RET | syscall.BPF_K, K: seccompRetAllow},
	}
	prog := syscall.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}
	fd, _, e := syscall.RawSyscall(sysSeccomp, seccompSetModeFilter, seccompFlagNewListener, uintptr(unsafe.Pointer(&prog)))
	if e != 0 {
		fail(fmt.Errorf("seccomp: %w", e))
	}
	if err := syscall.Sendmsg(3, []byte{0}, syscall.UnixRights(int(fd)), nil, 0); err != nil {
		fail(fmt.Errorf("send listener: %w", err))
	}
	_ = syscall.Close(int(fd))
	_ = syscall.Close(3)
	fail(syscall.Exec(path, []string{path}, os.Environ()))
}

// startUnderFakeClock starts path with env, its clocks answered by clk. The returned command has been started.
func startUnderFakeClock(path string, env []string, clk *fakeClocks, stdout *lineLog) (*exec.Cmd, error) {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	mine, theirs := os.NewFile(uintptr(pair[0]), "clock-recv"), os.NewFile(uintptr(pair[1]), "clock-send")
	defer mine.Close()
	cmd := exec.Command("/proc/self/exe", childArg, path)
	cmd.Env = env
	cmd.ExtraFiles = []*os.File{theirs}
	cmd.Stdout, cmd.Stderr = stdout, stdout
	cmd.SysProcAttr = &syscall.SysProcAttr{Ptrace: true}
	errc := make(chan error, 1)
	go func() {
		// ptrace requests must come from the thread that started the tracee.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		errc <- traceToExec(cmd)
	}()
	err = <-errc
	theirs.Close()
	if err != nil {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		return nil, err
	}
	fd, err := recvFD(int(mine.Fd()))
	if err == nil {
		err = clk.attach(fd, cmd.Process.Pid)
	}
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, err
	}
	return cmd, nil
}

// traceToExec starts cmd traced, lets the child run up to its exec of the API, hides the vDSO there and detaches.
func traceToExec(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	pid := cmd.Process.Pid
	first := true
	for {
		var ws syscall.WaitStatus
		if _, err := syscall.Wait4(pid, &ws, syscall.WALL, nil); err != nil {
			if errors.Is(err, syscall.EINTR) {
				continue
			}
			return fmt.Errorf("wait: %w", err)
		}
		if ws.Exited() || ws.Signaled() {
			return fmt.Errorf("the child ended before it ran the API: %v", ws)
		}
		if !ws.Stopped() {
			continue
		}
		sig := ws.StopSignal()
		switch {
		case first && sig == syscall.SIGTRAP: // the exec of this program
			first = false
			if err := syscall.PtraceSetOptions(pid, syscall.PTRACE_O_TRACEEXEC); err != nil {
				return fmt.Errorf("PTRACE_SETOPTIONS: %w", err)
			}
			sig = 0
		case sig == syscall.SIGTRAP && ws.TrapCause() == syscall.PTRACE_EVENT_EXEC: // the exec of the API
			if err := hideVDSO(pid); err != nil {
				return err
			}
			return syscall.PtraceDetach(pid)
		case sig == syscall.SIGTRAP:
			sig = 0
		}
		if err := syscall.PtraceCont(pid, int(sig)); err != nil {
			return fmt.Errorf("PTRACE_CONT: %w", err)
		}
	}
}

// hideVDSO turns the auxiliary vector's AT_SYSINFO_EHDR into AT_IGNORE on the stack of a process stopped at exec.
func hideVDSO(pid int) error {
	var regs syscall.PtraceRegs
	if err := syscall.PtraceGetRegs(pid, &regs); err != nil {
		return fmt.Errorf("PTRACE_GETREGS: %w", err)
	}
	word := func(addr uintptr) (uint64, error) {
		var b [8]byte
		if _, err := syscall.PtracePeekData(pid, addr, b[:]); err != nil {
			return 0, fmt.Errorf("PTRACE_PEEKDATA: %w", err)
		}
		return binary.LittleEndian.Uint64(b[:]), nil
	}
	sp := uintptr(regs.Rsp)
	argc, err := word(sp)
	if err != nil {
		return err
	}
	p := sp + 8 + 8*uintptr(argc) + 8 // past argc, argv and its NULL
	for {                             // past envp and its NULL
		v, err := word(p)
		if err != nil {
			return err
		}
		p += 8
		if v == 0 {
			break
		}
	}
	for ; ; p += 16 {
		typ, err := word(p)
		if err != nil {
			return err
		}
		switch typ {
		case atNull:
			return fmt.Errorf("no AT_SYSINFO_EHDR in the auxiliary vector")
		case atVDSO:
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], atIgnore)
			if _, err := syscall.PtracePokeData(pid, p, b[:]); err != nil {
				return fmt.Errorf("PTRACE_POKEDATA: %w", err)
			}
			return nil
		}
	}
}

func recvFD(sock int) (int, error) {
	buf, oob := make([]byte, 1), make([]byte, syscall.CmsgSpace(4))
	_, oobn, _, _, err := syscall.Recvmsg(sock, buf, oob, 0)
	if err != nil {
		return -1, fmt.Errorf("receive the seccomp listener: %w", err)
	}
	msgs, err := syscall.ParseSocketControlMessage(oob[:oobn])
	if err != nil || len(msgs) != 1 {
		return -1, fmt.Errorf("receive the seccomp listener: %d messages, %v", len(msgs), err)
	}
	fds, err := syscall.ParseUnixRights(&msgs[0])
	if err != nil || len(fds) != 1 {
		return -1, fmt.Errorf("receive the seccomp listener: %d fds, %v", len(fds), err)
	}
	return fds[0], nil
}

// fakeClocks answers the API's clock reads: CLOCK_REALTIME with wall, CLOCK_MONOTONIC with mono. Both move only
// when told to.
type fakeClocks struct {
	mu        sync.Mutex
	wall      time.Time
	mono      int64 // nanoseconds
	wallReads int
	lastWall  time.Time // when the last CLOCK_REALTIME read arrived, in this process's time
	err       error

	fd   int
	mem  *os.File
	stop chan struct{}
	done chan struct{}
}

func newFakeClocks(t0 time.Time) (*fakeClocks, error) {
	var ts syscall.Timespec
	if _, _, e := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, clockMonotonic, uintptr(unsafe.Pointer(&ts)), 0); e != 0 {
		return nil, fmt.Errorf("clock_gettime: %w", e)
	}
	return &fakeClocks{wall: t0, mono: ts.Nano(), fd: -1, stop: make(chan struct{}), done: make(chan struct{})}, nil
}

func (c *fakeClocks) attach(fd, pid int) error {
	mem, err := os.OpenFile(fmt.Sprintf("/proc/%d/mem", pid), os.O_RDWR, 0)
	if err != nil {
		syscall.Close(fd)
		return err
	}
	c.fd, c.mem = fd, mem
	go c.loop()
	return nil
}

func (c *fakeClocks) loop() {
	defer close(c.done)
	// Every clock read of the API waits on this loop, so it keeps a thread of its own.
	runtime.LockOSThread()
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		pfd := pollFd{fd: int32(c.fd), events: pollIn}
		n, _, e := syscall.Syscall(syscall.SYS_POLL, uintptr(unsafe.Pointer(&pfd)), 1, pollTimeoutMS)
		if e == syscall.EINTR || n == 0 {
			continue
		}
		if e != 0 {
			c.fail(fmt.Errorf("poll: %w", e))
			return
		}
		if pfd.revents&pollIn == 0 && pfd.revents&(pollErr|pollHup|pollNval) != 0 {
			return // no process left under the filter
		}
		var req seccompNotif
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(c.fd), seccompIoctlNotifRecv, uintptr(unsafe.Pointer(&req))); e != 0 {
			if e == syscall.EINTR || e == syscall.ENOENT {
				continue
			}
			c.fail(fmt.Errorf("SECCOMP_IOCTL_NOTIF_RECV: %w", e))
			return
		}
		var sec, nsec int64
		c.mu.Lock()
		switch {
		case req.Data.Nr == sysClockGettime && req.Data.Args[0] == clockRealtime:
			sec, nsec = c.wall.Unix(), int64(c.wall.Nanosecond())
			c.wallReads++
			c.lastWall = time.Now()
		case req.Data.Nr == sysClockGettime && req.Data.Args[0] == clockMonotonic:
			sec, nsec = c.mono/1e9, c.mono%1e9
		default:
			c.mu.Unlock()
			c.fail(fmt.Errorf("unexpected system call %d(%d)", req.Data.Nr, req.Data.Args[0]))
			return
		}
		c.mu.Unlock()
		c.answer(req.ID, req.Data.Args[1], sec, nsec)
	}
}

func (c *fakeClocks) answer(id, addr uint64, sec, nsec int64) {
	var ts [16]byte
	binary.LittleEndian.PutUint64(ts[0:], uint64(sec))
	binary.LittleEndian.PutUint64(ts[8:], uint64(nsec))
	if _, err := c.mem.WriteAt(ts[:], int64(addr)); err != nil {
		c.fail(fmt.Errorf("write the time: %w", err))
	}
	resp := seccompNotifResp{ID: id}
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(c.fd), seccompIoctlNotifSend, uintptr(unsafe.Pointer(&resp)))
	if e != 0 && e != syscall.ENOENT { // ENOENT: the thread is gone
		c.fail(fmt.Errorf("SECCOMP_IOCTL_NOTIF_SEND: %w", e))
	}
}

func (c *fakeClocks) fail(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err == nil {
		c.err = err
	}
}

// Err is the first failure of the clocks themselves.
func (c *fakeClocks) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// Wall is CLOCK_REALTIME's fake value.
func (c *fakeClocks) Wall() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.wall
}

// AdvanceWall moves CLOCK_REALTIME only, as the recorder's clock.Fake.Advance does.
func (c *fakeClocks) AdvanceWall(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wall = c.wall.Add(d)
}

// AdvanceMono moves CLOCK_MONOTONIC only, which fires the API's timers that fall due.
func (c *fakeClocks) AdvanceMono(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mono += int64(d)
}

// WallReads counts the CLOCK_REALTIME reads so far.
func (c *fakeClocks) WallReads() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.wallReads
}

// Quiet waits until no CLOCK_REALTIME read has arrived for d, and at least d from now; it gives up after limit.
func (c *fakeClocks) Quiet(d, limit time.Duration) error {
	start := time.Now()
	for {
		time.Sleep(5 * time.Millisecond)
		c.mu.Lock()
		last := c.lastWall
		c.mu.Unlock()
		if time.Since(start) >= d && time.Since(last) >= d {
			return nil
		}
		if time.Since(start) > limit {
			return fmt.Errorf("the API kept reading the clock for %v", limit)
		}
	}
}

// close stops the loop; the API must have been killed first.
func (c *fakeClocks) close() {
	close(c.stop)
	if c.fd >= 0 {
		<-c.done
		syscall.Close(c.fd)
	}
	if c.mem != nil {
		c.mem.Close()
	}
}
