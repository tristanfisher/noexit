package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Config struct {
	ExitCode  int  // default 0
	ExitDelay int  // default 0
	Feedback  bool // should we show starting/exiting text
}

func main() {
	var exitCodeFlag = flag.Int("code", 0, "Exit code to return on termination")
	var exitDelayFlag = flag.Int("exitDelay", 0, "Delay specified seconds before exit")
	var feedbackFlag = flag.Bool("feedback", false, "Provide feedback during operation")
	flag.Parse()

	c := &Config{
		ExitCode:  *exitCodeFlag,
		ExitDelay: *exitDelayFlag,
		Feedback:  *feedbackFlag,
	}

	shutdownChan := make(chan os.Signal, 1)
	// catch likely syscalls for clean shutdown
	signal.Notify(shutdownChan, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)

	if c.Feedback {
		fmt.Println("noexit: blocking")
	}

	select {
	case <-shutdownChan:
		break
	}

	if c.ExitDelay > 0 {
		wait := time.NewTimer(time.Duration(c.ExitDelay) * time.Second)
		<-wait.C
	}

	if c.Feedback {
		fmt.Println("noexit: exiting")
	}

	os.Exit(c.ExitCode)
}
