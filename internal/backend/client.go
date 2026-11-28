package backend

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/YangAoLib/nacosctl/internal/profile"
)

type NamespaceInput struct{ ID, Name, Description string }
type ConfigKey struct{ Namespace, Group, DataID string }
type ConfigListInput struct {
	ConfigKey
	Page, Size int
}
type ServiceKey struct{ Namespace, Group, Name string }
type ServiceListInput struct {
	Namespace, Group string
	Page, Size       int
}

type Client interface {
	Login() error
	NamespaceList() (json.RawMessage, error)
	NamespaceGet(string) (json.RawMessage, error)
	NamespaceWrite(string, NamespaceInput) error
	ConfigList(ConfigListInput) (json.RawMessage, error)
	ConfigGet(ConfigKey) (string, error)
	ConfigSet(ConfigKey, string, string) error
	ConfigDelete(ConfigKey) error
	ServiceList(ServiceListInput) (json.RawMessage, error)
	ServiceGet(ServiceKey) (json.RawMessage, error)
	ServiceWrite(string, ServiceKey) error
	InstanceList(ServiceKey) (json.RawMessage, error)
}

type apiClient struct {
	profile profile.Profile
	base    *url.URL
	client  *http.Client
	token   *string
}

type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.Status, e.Message) }

func New(p profile.Profile) (Client, error) {
	base, err := url.Parse(p.URL)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("连接 URL 必须是 HTTP 或 HTTPS 地址，可包含上下文路径")
	}
	if base.Path == "" {
		base.Path = "/nacos"
	}
	client := apiClient{profile: p, base: base, token: new(string), client: &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	switch p.ServerType {
	case "rnacos":
		return rnacosBackend{api: client}, nil
	case "nacos3":
		return nacos3Backend{api: client}, nil
	default:
		return nil, fmt.Errorf("未知服务端类型 %q，应为 rnacos 或 nacos3", p.ServerType)
	}
}

func (a apiClient) request(method, path string, query, form url.Values) ([]byte, error) {
	endpoint := *a.base
	endpoint.Path = strings.TrimSuffix(endpoint.Path, "/") + path
	endpoint.RawQuery = query.Encode()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, endpoint.String(), body)
	if err != nil {
		return nil, err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if a.profile.ServerType == "nacos3" && *a.token != "" {
		req.Header.Set("Authorization", "Bearer "+*a.token)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		var transport *url.Error
		if errors.As(err, &transport) {
			err = transport.Err
		}
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &apiError{Status: resp.StatusCode, Message: method + " " + path + " " + http.StatusText(resp.StatusCode)}
	}
	return io.ReadAll(resp.Body)
}

func decode[T any](data []byte) (T, error) {
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		return result, errors.New("服务端返回的 JSON 格式不符合接口契约")
	}
	return result, nil
}

func requireTrue(data []byte) error {
	if strings.TrimSpace(string(data)) != "true" {
		return errors.New("服务端未确认操作成功")
	}
	return nil
}
