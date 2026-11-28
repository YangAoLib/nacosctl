package backend

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type rnacosBackend struct{ api apiClient }

func (b rnacosBackend) Login() error {
	if b.api.profile.Username == "" {
		return nil
	}
	form := url.Values{"username": {b.api.profile.Username}, "password": {b.api.profile.Password}}
	body, err := b.api.request(http.MethodPost, "/v1/auth/users/login", nil, form)
	if err != nil {
		return err
	}
	response, err := decode[struct {
		AccessToken string `json:"accessToken"`
	}](body)
	if err != nil {
		return fmt.Errorf("decode login response: %w", err)
	}
	if response.AccessToken == "" {
		return errors.New("login response did not contain accessToken")
	}
	*b.api.token = response.AccessToken
	return nil
}

func (b rnacosBackend) withToken(query url.Values) url.Values {
	if query == nil {
		query = url.Values{}
	}
	if b.api.token != nil && *b.api.token != "" {
		query.Set("accessToken", *b.api.token)
	}
	return query
}

func (b rnacosBackend) NamespaceList() (json.RawMessage, error) {
	return b.requestNamespace(http.MethodGet, "/v2/console/namespace/list", nil, nil)
}

func (b rnacosBackend) NamespaceGet(id string) (json.RawMessage, error) {
	query := url.Values{"namespaceId": {id}}
	return b.requestNamespace(http.MethodGet, "/v2/console/namespace", query, nil)
}

func (b rnacosBackend) NamespaceWrite(op string, value NamespaceInput) error {
	query := url.Values{}
	form := url.Values{}
	var method, path string
	switch op {
	case "create":
		method, path = http.MethodPost, "/v2/console/namespace"
		form.Set("customNamespaceId", value.ID)
		form.Set("namespaceName", value.Name)
		form.Set("namespaceDesc", value.Description)
	case "update":
		method, path = http.MethodPut, "/v2/console/namespace"
		form.Set("namespace", value.ID)
		form.Set("namespaceShowName", value.Name)
		form.Set("namespaceDesc", value.Description)
	case "delete":
		method, path = http.MethodDelete, "/v2/console/namespace"
		query.Set("namespaceId", value.ID)
	default:
		return fmt.Errorf("unsupported namespace operation %q", op)
	}
	body, err := b.api.request(method, path, b.withToken(query), form)
	if err != nil {
		return err
	}
	return requireTrueFromResult(body)
}

func (b rnacosBackend) ConfigList(q ConfigListInput) (json.RawMessage, error) {
	query := b.withToken(url.Values{})
	setConfigKey(query, q.ConfigKey)
	query.Set("search", "accurate")
	query.Set("pageNo", strconv.Itoa(q.Page))
	query.Set("pageSize", strconv.Itoa(q.Size))
	return b.api.request(http.MethodGet, "/v1/cs/configs", query, nil)
}

func (b rnacosBackend) ConfigGet(key ConfigKey) (string, error) {
	body, err := b.api.request(http.MethodGet, "/v1/cs/configs", b.withToken(configValues(key)), nil)
	return string(body), err
}

func (b rnacosBackend) ConfigSet(key ConfigKey, content, kind string) error {
	form := configValues(key)
	form.Set("content", content)
	if kind != "" {
		form.Set("type", kind)
	}
	body, err := b.api.request(http.MethodPost, "/v1/cs/configs", b.withToken(nil), form)
	if err != nil {
		return err
	}
	return requireTrue(body)
}

func (b rnacosBackend) ConfigDelete(key ConfigKey) error {
	body, err := b.api.request(http.MethodDelete, "/v1/cs/configs", b.withToken(configValues(key)), nil)
	if err != nil {
		return err
	}
	return requireTrue(body)
}

func (b rnacosBackend) ServiceList(q ServiceListInput) (json.RawMessage, error) {
	query := b.withToken(url.Values{"namespaceId": {q.Namespace}, "groupName": {q.Group}, "pageNo": {strconv.Itoa(q.Page)}, "pageSize": {strconv.Itoa(q.Size)}})
	return b.api.request(http.MethodGet, "/v1/ns/service/list", query, nil)
}

func (b rnacosBackend) ServiceGet(key ServiceKey) (json.RawMessage, error) {
	query := b.withToken(url.Values{"namespaceId": {key.Namespace}, "serviceName": {groupedServiceName(key)}})
	return b.api.request(http.MethodGet, "/v1/ns/service", query, nil)
}

func (b rnacosBackend) ServiceWrite(op string, key ServiceKey) error {
	query := b.withToken(url.Values{})
	form := url.Values{}
	method := ""
	switch op {
	case "create":
		method = http.MethodPost
		form.Set("namespaceId", key.Namespace)
		form.Set("groupName", key.Group)
		form.Set("serviceName", key.Name)
	case "delete":
		method = http.MethodDelete
		query.Set("namespaceId", key.Namespace)
		query.Set("groupName", key.Group)
		query.Set("serviceName", key.Name)
	default:
		return fmt.Errorf("unsupported service operation %q", op)
	}
	body, err := b.api.request(method, "/v1/ns/service", query, form)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(body)) != "ok" {
		return fmt.Errorf("unexpected service response %q", strings.TrimSpace(string(body)))
	}
	return nil
}

func (b rnacosBackend) InstanceList(key ServiceKey) (json.RawMessage, error) {
	query := b.withToken(url.Values{"namespaceId": {key.Namespace}, "groupName": {key.Group}, "serviceName": {groupedServiceName(key)}})
	return b.api.request(http.MethodGet, "/v1/ns/instance/list", query, nil)
}

func configValues(key ConfigKey) url.Values {
	return url.Values{"dataId": {key.DataID}, "group": {key.Group}, "tenant": {key.Namespace}}
}

func setConfigKey(values url.Values, key ConfigKey) {
	values.Set("dataId", key.DataID)
	values.Set("group", key.Group)
	values.Set("tenant", key.Namespace)
}

func (b rnacosBackend) requestNamespace(method, path string, query, form url.Values) (json.RawMessage, error) {
	body, err := b.api.request(method, path, b.withToken(query), form)
	if err != nil {
		return nil, err
	}
	result, err := decode[struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
		Msg  string          `json:"message"`
	}](body)
	if err != nil {
		return nil, err
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("r-nacos namespace error %d: %s", result.Code, result.Msg)
	}
	if len(result.Data) == 0 || string(result.Data) == "null" {
		return nil, errors.New("r-nacos namespace response missing data")
	}
	return result.Data, nil
}

func requireTrueFromResult(data []byte) error {
	result, err := decode[struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
		Msg  string          `json:"message"`
	}](data)
	if err != nil {
		return err
	}
	if result.Code != 0 {
		return fmt.Errorf("r-nacos namespace operation error %d: %s", result.Code, result.Msg)
	}
	return requireTrue(result.Data)
}

func groupedServiceName(key ServiceKey) string { return key.Group + "@@" + key.Name }
