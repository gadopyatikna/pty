# 🧩 run docker go cntr
```bash
docker run --rm -it \
  -v "$PWD":/app \
  -w /app \
  -p 8080:8080 \
  golang:1.24 bash
```

# for dlv debug:
```bash
docker run --rm -it \
  -v "$PWD":/app \
  -w /app \
  -p 8080:8080 \
  -p 40000:40000 \
  golang:1.24 bash

go build -gcflags "all=-N -l" -o pty-test-server

dlv --listen=:40000 --headless=true --log=true --log-output=debugger,debuglineerr,gdbwire,lldbout,rpc --accept-multiclient --api-version=2 exec ./pty-test-server 0.0.0.0:8080

go install github.com/go-delve/delve/cmd/dlv@latest
export PATH=$PATH:/go/bin

ps aux | grep pty 
dlv attach <PID> --headless --listen=:40000 --api-version=2 --accept-multiclient
```

# via dockerfile
```bash
docker build -t go-debug-app .  
docker run --rm -it \
  -w /app \
  -p 8080:8080 \
  -p 40000:40000 \
   go-debug-app
```