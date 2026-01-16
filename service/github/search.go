package search

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	. "github.com/neeraja-goli/github-search-service/gen/github"

	auth "github.com/neeraja-goli/github-search-service/service/interceptor"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GithubSearchResponse struct {
	Items []struct {
		HTMLURL    string `json:"html_url"`
		Repository struct {
			HTMLURL string `json:"html_url"`
		} `json:"repository"`
	} `json:"items"`
}

type Server struct {
	UnimplementedGithubSearchServiceServer
}

func NewSearchServer() (*Server, error) {
	return &Server{}, nil
}

func (s *Server) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {

	log.Printf("Received request for search with search_term:%v ", req.SearchTerm)
	if strings.TrimSpace(req.SearchTerm) == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"search_term is required",
		)
	}

	results, err := SearchGithub(
		ctx,
		req.SearchTerm,
		req.User,
		int(req.Page),
		int(req.PerPage),
	)
	if err != nil {
		return nil, err
	}

	return &SearchResponse{
		Results: results,
	}, nil
}

func SearchGithub(ctx context.Context, term, user string, page, perPage int) ([]*Result, error) {

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 || perPage > 100 {
		perPage = 30
	}
	filter := term
	if user != "" {
		filter = fmt.Sprintf("%s user:%s", term, user)
	}

	url := url.URL{
		Scheme: "https",
		Host:   "api.github.com",
		Path:   "/search/code",
	}
	query := url.Query()
	query.Set("q", filter)
	query.Set("page", strconv.Itoa(page))
	query.Set("per_page", strconv.Itoa(perPage))
	url.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url.String(), nil)
	if err != nil {
		log.Println(err)
		return nil, status.Error(codes.Internal, "Internal server error")
	}

	req.Header.Set("Accept", "application/vnd.github+json")

	githubToken, ok := ctx.Value(auth.GithubTokenKey).(string)
	if !ok || githubToken == "" {
		return nil, status.Error(
			codes.Unauthenticated,
			"github token missing in context",
		)
	}

	if githubToken != "" {
		req.Header.Set("Authorization", "Bearer "+githubToken)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to search code in github: %v", err)
		return nil, status.Error(codes.Internal, "Failed to search code in github")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to search code in github with status code : %v", resp.StatusCode))
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to read response %v", err))
	}

	var githubSearchResponse GithubSearchResponse
	if err := json.Unmarshal(body, &githubSearchResponse); err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to process response %v", err))
	}
	results := make([]*Result, 0, len(githubSearchResponse.Items))
	for _, item := range githubSearchResponse.Items {
		results = append(results, &Result{
			FileUrl: item.HTMLURL,
			Repo:    item.Repository.HTMLURL,
		})
	}

	return results, nil
}
