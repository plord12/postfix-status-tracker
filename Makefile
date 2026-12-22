NAME=postfix-status-tracker
LINUXARM64BINDIR=bin-linux-arm64
LINUXAMD64BINDIR=bin-linux-amd64
SOURCES=$(wildcard *.go) 

all: ${LINUXARM64BINDIR} ${LINUXAMD64BINDIR} ${LINUXARM64BINDIR}/${NAME} ${LINUXAMD64BINDIR}/${NAME}

${LINUXARM64BINDIR}:
	mkdir -p ${LINUXARM64BINDIR}
${LINUXAMD64BINDIR}:
	mkdir -p ${LINUXAMD64BINDIR}

${LINUXARM64BINDIR}/${NAME}: ${SOURCES} 
	GOARCH=arm64 GOOS=linux go build -o $@ -ldflags "-s -w"
${LINUXAMD64BINDIR}/${NAME}: ${SOURCES} 
	GOARCH=amd64 GOOS=linux go build -o $@ -ldflags "-s -w"

run:
	go run ${SOURCES}

clean:
	@go clean
	-@rm -rf ${LINUXARM64BINDIR} ${LINUXAMD64BINDIR} 2>/dev/null || true
