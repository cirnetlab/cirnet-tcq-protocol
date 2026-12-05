//go:build gomock || generate

package quic

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_send_conn_test.go github.com/cirnetlab/cirnet-tcq-protocol SendConn"
type SendConn = sendConn

//go:generate sh -c "go tool mockgen -typed -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -mock_names Conn=MockRawConn -destination mock_raw_conn_test.go github.com/cirnetlab/cirnet-tcq-protocol/internal/udp Conn"

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_sender_test.go github.com/cirnetlab/cirnet-tcq-protocol Sender"
type Sender = sender

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_stream_sender_test.go github.com/cirnetlab/cirnet-tcq-protocol StreamSender"
type StreamSender = streamSender

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_stream_control_frame_getter_test.go github.com/cirnetlab/cirnet-tcq-protocol StreamControlFrameGetter"
type StreamControlFrameGetter = streamControlFrameGetter

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_stream_frame_getter_test.go github.com/cirnetlab/cirnet-tcq-protocol StreamFrameGetter"
type StreamFrameGetter = streamFrameGetter

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_frame_source_test.go github.com/cirnetlab/cirnet-tcq-protocol FrameSource"
type FrameSource = frameSource

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_ack_frame_source_test.go github.com/cirnetlab/cirnet-tcq-protocol AckFrameSource"
type AckFrameSource = ackFrameSource

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_sealing_manager_test.go github.com/cirnetlab/cirnet-tcq-protocol SealingManager"
type SealingManager = sealingManager

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_unpacker_test.go github.com/cirnetlab/cirnet-tcq-protocol Unpacker"
type Unpacker = unpacker

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_packer_test.go github.com/cirnetlab/cirnet-tcq-protocol Packer"
type Packer = packer

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_conn_runner_test.go github.com/cirnetlab/cirnet-tcq-protocol ConnRunner"
type ConnRunner = connRunner

//go:generate sh -c "go tool mockgen -typed -build_flags=\"-tags=gomock\" -package quic -self_package github.com/cirnetlab/cirnet-tcq-protocol -destination mock_packet_handler_test.go github.com/cirnetlab/cirnet-tcq-protocol PacketHandler"
type PacketHandler = packetHandler
