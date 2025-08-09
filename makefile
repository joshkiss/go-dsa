APP_EXECUTABLE=dsa.exe

build:
	go build -o ${APP_EXECUTABLE} *.go

run: 
	go run *.go

run-build: build
	./${APP_EXECUTABLE}

clean:
	go clean
	rm ${APP_EXECUTABLE}

