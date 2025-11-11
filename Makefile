all: build

build:
	#
	# Building API server...
	#
	cd api/serve ; go build .
	#
	# Building transaction consumer...
	#
	cd cmd/consumer ; go build .
	#
	# Building transaction generator...
	#
	cd cmd/generator ; go build .
	#
	# Building frontend...
	#
	cd frontend ; bun install ; bun run build
	#
	# Done.
	#

test:
	go test ./internal/fail
	go test ./api/serve

clean:
	#
	# Cleaning built files...
	#
	rm -f api/serve/serve api/serve/serve.exe
	rm -f cmd/consumer/consumer cmd/consumer/consumer.exe
	rm -f cmd/generator/generator cmd/generator/generator.exe
	rm -rf frontend/dist/
	#
	# Done.
	#
