# Github Search Service
A gRPC service written in Go that searches GitHub code using the GitHub Search API.

## Prerequisites
- Go 1.20+ . Go can be installed from [here](https://go.dev/doc/install)
- GitHub Personal Access Token (PAT)

## API spec
Find the gRPC api this service implements [here](./proto/github/search.proto)

### Search request params
- `search_term` - term to search in code.
- `user` - Filter search to specific user.
- `page` - The page number of the results to fetch. Default: 1
- `per_page` - The number of results per page (max 100). Default: 30.

### Search API response
Response is array of results which contains:
- `file_url` - File url where the code is found.
- `repo` - Github repo url where the code is found.

## Installation
- Execute below commands to install required libraries for the program to run.
```
go mod tidy
go mod vendor
```


## Local developement


- Install protoc on macOS using 
```
brew install protobuf
```
Refer these [steps](https://protobuf.dev/installation/) for other OS.

- Install following plugins for gRPC
```
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Make sure Go bin is in PATH:
```
export PATH="$PATH:$(go env GOPATH)/bin"
```

- Generate Go code from proto in case of any new changes
```
protoc \
  --go_out=. \
  --go-grpc_out=. \
  proto/github/search.proto
```

## Run the server

- Run below command to start the grpc server
```
./server
```
 OR 

- run directly using:
```
go run ./cmd/server
```

## Authentication
- Generate a Github Personal access token using steps [here](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens).

and add to the .env file
```
GITHUB_TOKEN=<access-token>
```

## Calling Search api
- Run client code which calls the github search service and hits the grpc endpoint.
```
go run client/main.go
```
Modify the request parameters as needed and verify the result.
