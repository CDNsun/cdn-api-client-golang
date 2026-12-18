# CDNsun CDN API client for Go

A Go client for the CDNsun CDN API.

## Requirements

Go 1.26.12 or later. No external dependencies.

## Installation

Run this command in your application's module directory:

```sh
go get github.com/CDNsun/cdn-api-client-golang/v2
```

## Authentication

Set `CDNSUN_USERNAME` and `CDNSUN_PASSWORD` to your [CDN API credentials](https://cdnsun.com/knowledgebase/api/creating-and-accessing-a-cdn-api), not your dashboard login.

## Usage

Call `Get`, `Post`, `Put` or `Delete` with a relative path and data. Pass `nil` for no data. Each call returns the complete decoded JSON response as `any` and an `error`. JSON numbers are decoded as `json.Number`.

### Get CDN service reports

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/CDNsun/cdn-api-client-golang/v2"
)

func main() {
	client, err := cdnsun.NewCdnApiClient(os.Getenv("CDNSUN_USERNAME"), os.Getenv("CDNSUN_PASSWORD"))
	if err != nil {
		log.Fatal(err)
	}

	report, err := client.Get("cdns/123/reports", map[string]any{"type": "GB", "period": "24h"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(report)
}
```

Replace `123` with your CDN service ID.

### Purge CDN service content

Use the same client to remove files from the CDN cache:

```go
_, err = client.Post("cdns/123/purge", map[string]any{
	"purge_paths": []string{"/images/image1.jpg", "/images/image2.jpg"},
})
if err != nil {
	log.Fatal(err)
}
```

## Error handling

The client returns an error if the request fails. An `*cdnsun.APIError` includes the error message, HTTP status code and JSON response body, if available.

```go
response, err := client.Get("cdns/123", nil)
if apiErr, ok := err.(*cdnsun.APIError); ok {
	fmt.Fprintf(os.Stderr, "HTTP %d: %s\n", apiErr.Status, apiErr.Message)
} else if err != nil {
	fmt.Fprintln(os.Stderr, err)
} else {
	fmt.Println(response)
}
```

## API documentation

[CDNsun CDN API documentation](https://cdnsun.com/knowledgebase/api/documentation)