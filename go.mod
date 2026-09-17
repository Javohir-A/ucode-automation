module ucode-phone-cleanup

go 1.23.2

require github.com/ucode-io/ucode_sdk v0.0.0

require (
	github.com/eclipse/paho.mqtt.golang v1.5.0 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	golang.org/x/net v0.27.0 // indirect
	golang.org/x/sync v0.7.0 // indirect
)

replace github.com/ucode-io/ucode_sdk => ./ucode_repos/ucode_sdk
