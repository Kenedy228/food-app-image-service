package consts

const ImageDirectExchangeName = "image_direct"

const DirectExchangeType = "direct"

const ConvertImageQueueName = "convert"

const ConvertImageRoutingKey = "convert"

type Acktype int

const (
	Ack Acktype = iota
	NackDiscard
	NackRequeue
)
