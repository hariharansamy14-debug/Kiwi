package syscall



// Syscall numbers (user‑space API).
const (
    SysAlloc      = 1 // allocate one physical frame, returns address
    SysFree       = 2 // free a previously allocated frame (addr in a0)
    SysWrite      = 3 // write(fd, buf, count) – currently only serial (fd=1)
    SysExit       = 4 // exit(status)
    SysGetPID     = 5 // getpid()
    SysOpen       = 6 // open(path, flags)
    SysRead       = 7 // read(fd, buf, count)
    SysClose      = 8 // close(fd)
    SysSocket     = 9 // socket(domain, typ, proto)
    SysConnect    = 10 // connect(sockfd, addr, addrlen)
    SysFork       = 11 // fork()
    SysExecve     = 12 // execve(path, argv, envp)
    SysYield      = 13 // yield CPU (scheduler)
    SysShutdown   = 14 // shutdown the kernel (placeholder)
)

// Dispatch removed – use the implementation in table.go
