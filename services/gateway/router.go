package gateway

import (
	"encoding/json"
	"strings"

	"app/models"
)

type MatchedRoute struct {
	Route          models.UpstreamRoute
	UpstreamPath   string
	RequiredScopes []string
}

func MatchRoute(routes []models.UpstreamRoute, method, requestPath string) (*MatchedRoute, bool) {
	method = strings.ToUpper(method)
	reqSegs := splitPath(requestPath)

	for _, rt := range routes {
		if !rt.IsEnabled || strings.ToUpper(rt.Method) != method {
			continue
		}
		patSegs := splitPath(rt.PublicPath)
		if len(patSegs) != len(reqSegs) {
			continue
		}

		params := make(map[string]string)
		matched := true
		for i := range patSegs {
			p := patSegs[i]
			if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") && len(p) > 2 {
				params[p[1:len(p)-1]] = reqSegs[i]
				continue
			}
			if p != reqSegs[i] {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}

		upstreamPath := rt.UpstreamPath
		for k, v := range params {
			upstreamPath = strings.ReplaceAll(upstreamPath, "{"+k+"}", v)
		}

		var scopes []string
		if rt.RequiredScopes != nil && *rt.RequiredScopes != "" {
			_ = json.Unmarshal([]byte(*rt.RequiredScopes), &scopes)
		}

		return &MatchedRoute{
			Route:          rt,
			UpstreamPath:   upstreamPath,
			RequiredScopes: scopes,
		}, true
	}

	return nil, false
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}
