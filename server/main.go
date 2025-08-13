package main

import (
	"context"
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	pb "t_rnd_grpc/proto"
)

type Person struct {
	Id          int32
	Name        string
	Email       string
	PhoneNumber string
}

var nextId int32 = 1
var persons = make(map[int32]Person)

type server struct {
	pb.UnimplementedPersonServiceServer
}

func (s *server) Create(ctx context.Context, req *pb.CreatePersonRequest) (*pb.PersonProfileResponse, error) {
	per := Person{
		Name:        req.GetName(),
		Email:       req.GetEmail(),
		PhoneNumber: req.GetPhoneNumber(),
	}
	if per.Email == "" || per.Name == "" || per.PhoneNumber == "" {
		return &pb.PersonProfileResponse{}, fmt.Errorf("empty fields")
	}
	per.Id = nextId
	persons[nextId] = per
	nextId++

	return &pb.PersonProfileResponse{
		Id:          per.Id,
		Name:        per.Name,
		Email:       per.Email,
		PhoneNumber: per.PhoneNumber,
	}, nil
}

func (s *server) Read(ctx context.Context, req *pb.SinglePersonRequest) (*pb.PersonProfileResponse, error) {
	id := req.GetId()
	person := persons[id]
	if person.Id == 0 {
		return &pb.PersonProfileResponse{}, fmt.Errorf("person not found")
	}
	return &pb.PersonProfileResponse{
		Id:          person.Id,
		Name:        person.Name,
		Email:       person.Email,
		PhoneNumber: person.PhoneNumber,
	}, nil
}

func (s *server) Update(ctx context.Context, req *pb.UpdatePersonRequest) (*pb.SuccessResponse, error) {
	id := req.GetId()

	person := persons[id]
	if person.Id == 0 {
		return &pb.SuccessResponse{Response: "person not found"}, fmt.Errorf("person not found")
	}

	person.Name = req.GetName()
	person.Email = req.GetEmail()
	person.PhoneNumber = req.GetPhoneNumber()
	if person.Name == "" || person.Email == "" || person.PhoneNumber == "" {
		return &pb.SuccessResponse{Response: "empty fields"}, fmt.Errorf("empty fields")
	}
	persons[id] = person
	return &pb.SuccessResponse{Response: "Done"}, nil
}

func (s *server) Delete(ctx context.Context, req *pb.SinglePersonRequest) (*pb.SuccessResponse, error) {
	id := req.GetId()
	person := persons[id]
	if person.Id == 0 {
		return &pb.SuccessResponse{Response: "person not found"}, fmt.Errorf("person not found")
	}
	delete(persons, id)
	return &pb.SuccessResponse{Response: "Done"}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Listen error: %w", err)
	}

	s := grpc.NewServer()
	pb.RegisterPersonServiceServer(s, &server{})

	log.Printf("server listening at %v", lis.Addr())

	if err = s.Serve(lis); err != nil {
		log.Fatalf("failed to server: %w", err)
	}
}
