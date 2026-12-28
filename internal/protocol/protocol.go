// Package protocol implements the client wire format.
//
// Every binary WebSocket frame carries one serialized pb.MessageWrapper:
//
//	message MessageWrapper {
//		int32 id = 1;       // request id, echoed back by the server
//		int32 proto_id = 2; // protocol id (nested Proto.ID of the message)
//		bytes data = 3;     // the serialized message itself
//	}
package protocol

import (
	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
)

// TipsProtoID is TipsMessage.Proto.ID.
const TipsProtoID int32 = 100001

// Request is a decoded inbound message.
type Request struct {
	ID      int32 // wrapper id, echoed in the response
	ProtoID int32
	Msg     proto.Message
	Raw     []byte
}

// DecodeWrapper parses the outer MessageWrapper of a WebSocket frame.
func DecodeWrapper(data []byte) (*pb.MessageWrapper, error) {
	w := &pb.MessageWrapper{}
	if err := proto.Unmarshal(data, w); err != nil {
		return nil, err
	}
	return w, nil
}

// EncodeWrapper serializes a MessageWrapper frame.
func EncodeWrapper(msgID, protoID int32, payload []byte) ([]byte, error) {
	w := &pb.MessageWrapper{Id: msgID, ProtoId: protoID, Data: payload}
	return proto.Marshal(w)
}
