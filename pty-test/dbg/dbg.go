package dbg

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func WaitForDebugger() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGUSR1) // pick any user signal
	fmt.Printf("PID %d waiting for debugger… send SIGUSR1 to continue\n", os.Getpid())
	<-sigs
}
