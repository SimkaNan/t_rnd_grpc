package main

import (
	"context"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"t_rnd_grpc/proto"
	"time"
)

func main() {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	cli, err := grpc.NewClient("localhost:8080", opts...)
	if err != nil {
		log.Fatalf("connect fail: %w", err)
	}
	defer cli.Close()

	client := proto.NewPersonServiceClient(cli)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	req := &proto.CreatePersonRequest{
		Name:        "Timur",
		Email:       "timti71@gmail.com",
		PhoneNumber: "843832740394",
	}
	res, err := client.Create(ctx, req)
	if err != nil {
		log.Fatalf("Client failed create person: %w", err)
	}
	fmt.Println(res)
}
