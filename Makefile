PROTO_DIR := proto
GOOGLE_API := api-common-protos

generate:
	protoc -I $(PROTO_DIR) -I $(GOOGLE_API) -I $(GOOGLE_API)/google \
        --experimental_allow_proto3_optional \
		--go_out=$(PROTO_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_DIR) --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=$(PROTO_DIR) --grpc-gateway_opt=paths=source_relative \
		$(PROTO_DIR)/user-service.proto

# Run `make generate` to generate the gRPC client