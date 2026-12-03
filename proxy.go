package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var ua = "mediaproxyoma/0.3 - https://github.com/Yonle/mediaproxyoma"
var ErrForbiddenContentType error = errors.New("forbidden content type")

func init() {
	if ua_n, e := os.LookupEnv("USER_AGENT"); e {
		ua = ua_n
	}
}

var timeout = 30 * time.Second

var hc = http.Client{
	Transport: &http.Transport{
		DisableCompression: true,
		DialContext: (&net.Dialer{
			Timeout: timeout,
		}).DialContext,

		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
	},
}

func ContentTypeNotAllowed(ct string) bool {
	// if it's not under any of the following, reject
	isMedia :=
		strings.HasPrefix(ct, "image/") ||
			strings.HasPrefix(ct, "video/") ||
			strings.HasPrefix(ct, "audio/")

	return !isMedia
}

func proxy(ctx context.Context, r *http.Request, origin_url string) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, r.Method, origin_url, nil)
	if err != nil {
		return nil, err
	}

	copyClientHeaders(req.Header, r.Header)
	req.Header.Set("User-Agent", ua)

	_resp, _err := hc.Do(req)
	if _err != nil {
		return nil, _err
	}

	if ContentTypeNotAllowed(_resp.Header.Get("content-type")) {
		_resp.Body.Close()
		return _resp, ErrForbiddenContentType
	}

	return _resp, _err
}

func buildUrl(upstr string, isStatic bool) string {
	var anim int
	if isStatic {
		anim = 0
	} else {
		anim = 1
	}
	return fmt.Sprintf("%s?url=%s&bw=0&t=1080&l=40&nr=1&a=%d", proxyhost, url.QueryEscape(upstr), anim)
}
