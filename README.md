# noexit 

`noexit` is simple keepalive script to prevent a shell from exiting without busy waiting.

## installation

```
❯❯❯ go install github.com/tristanfisher/noexit@latest
```

no external dependencies are required.

## usage

build and:

```
$ noexit

```

That's it.  Send a sighup, sigint, or sigterm to exit (an exit signal).

## options

You can change the exit code, delay before exiting after an exit signal is sent, or get feedback:

```
❯❯❯ ./noexit --help
Usage of ./noexit:
  -code int
        Exit code to return on termination
  -exitDelay int
        Delay specified seconds before exit
  -feedback
        Provide feedback during operation
```

in action:

```
❯❯❯ ./noexit -code 1 -exitDelay 3 -feedback 1
noexit: blocking
^C
noexit: exiting
❯❯❯ 
```