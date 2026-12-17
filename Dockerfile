FROM golang:1.27-alpine

RUN apk update
RUN apk upgrade
RUN apk add alpine-sdk git upx python3

ENV GOPATH /usr/local
ADD ./ /usr/local/src/github.com/pyrex41/shen-go
WORKDIR /usr/local/src/github.com/pyrex41/shen-go
# The kernel to compile in: docker build --build-arg SHEN_KERNEL=43.4 .
ARG SHEN_KERNEL=43.7
RUN SHEN_KERNEL="$SHEN_KERNEL" python3 -c 'import sys;sys.path.insert(0,"scripts");import kernels;kernels.selected()' && CGO_ENABLED=0 GOOS=linux go build -a -tags "shen${SHEN_KERNEL}" -ldflags '-extldflags "-static"' -o shen ./cmd/shen
RUN upx -9 --ultra-brute ./shen
RUN install ./shen /usr/local/bin/
