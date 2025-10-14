package kafka

type Message interface {
	Key() []byte
	Message() []byte
}
