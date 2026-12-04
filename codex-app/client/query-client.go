package client

import (
	"codex-app/model"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type InterpolService interface {
	Query(personalData model.PersonalData, ctx context.Context) *model.QueryResult
}

var InterpolClient InterpolService

type QueryClient struct {
	http.Client
	System        string
	createRequest func(personalData model.PersonalData, ctx context.Context) *http.Request
}

func InitQueryClient() {
	InterpolClient = QueryClient{
		Timeout: time.Second * 10,
		Transport: otelhttp.NewTransport(
			&http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		),
		System:        "Interpol",
		createRequest: interpolQuery,
	}
}

func interpolQuery(personalData model.PersonalData, ctx context.Context) *http.Request {
	targetUrl := fmt.Sprintf("http://localhost:8081/interpol/%s", personalData.LastName)
	req, _ := http.NewRequestWithContext(ctx, "GET",
		targetUrl, nil)

	return req
}

func (q QueryClient) Query(personalData model.PersonalData, ctx context.Context) *model.QueryResult {
	req := q.createRequest(personalData, ctx)
	resp, err := q.Do(req)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	var result model.QueryResult
	err = json.Unmarshal(data, &result)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	return &result
}

//func (q QueryClient) Query(personalData model.PersonalData, ctx context.Context) *model.QueryResult {
//	targetUrl := fmt.Sprintf("http://localhost:8081/interpol/%s", personalData.LastName)
//	req, _ := http.NewRequestWithContext(ctx, "GET",
//		targetUrl, nil)
//
//	resp, err := q.Do(req)
//	if err != nil {
//		fmt.Println(err)
//		return nil
//	}
//	defer resp.Body.Close()
//
//	data, err := io.ReadAll(resp.Body)
//	if err != nil {
//		fmt.Println(err)
//		return nil
//	}
//
//	var result model.QueryResult
//	err = json.Unmarshal(data, &result)
//	if err != nil {
//		fmt.Println(err)
//		return nil
//	}
//	return &result
//}
