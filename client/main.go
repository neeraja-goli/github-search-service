package main

import (
	"context"
	"log"
	"os"
	"time"

	pb "github.com/neeraja-goli/github-search-service/gen/github"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	token := os.Getenv("GITHUB_TOKEN")

	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewGithubSearchServiceClient(conn)

	md := metadata.New(map[string]string{
		"authorization": "Bearer " + token,
	})

	ctx, cancel := context.WithTimeout(
		metadata.NewOutgoingContext(context.Background(), md),
		10*time.Second,
	)
	defer cancel()

	response, err := client.Search(ctx, &pb.SearchRequest{
		SearchTerm: "abc-unix", //example
		User:       "gvanrossum",
		Page:       1,
		PerPage:    2,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, resultItem := range response.Results {
		log.Printf("Repo: %s\nFile: %s\n", resultItem.Repo, resultItem.FileUrl)
	}
}
