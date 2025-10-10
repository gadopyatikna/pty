docker run --rm -it \
  -v "$PWD":/app \
  -w /app \
  -p 8080:8080 \
  golang:1.24 bash
