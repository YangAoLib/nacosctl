package backend

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	nacos3LoginPath     = "/v3/auth/user/login"
	nacos3NamespacePath = "/v3/admin/core/namespace"
	nacos3ConfigPath    = "/v3/admin/cs/config"
	nacos3ServicePath   = "/v3/admin/ns/service"
	nacos3InstancePath  = "/v3/admin/ns/instance/list"
)

type nacos3Backend struct{ api apiClient }

type nacos3Result struct {
	Code    *int            `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (b nacos3Backend) Login() error {
	if b.api.profile.Username == "" {
		return nil
	}
	form := url.Values{
		"username": {b.api.profile.Username},
		"password": {b.api.profile.Password},
	}
	body, err := b.api.request(http.MethodPost, nacos3LoginPath, nil, form)
	if err != nil {
		return err
	}
	// 默认鉴权插件的登录响应直接返回令牌字段。
	result, err := decode[struct {
		AccessToken string `json:"accessToken"`
	}](body)
	if err != nil {
		return fmt.Errorf("读取 Nacos 登录响应: %w", err)
	}
	if strings.TrimSpace(result.AccessToken) == "" {
		return fmt.Errorf("Nacos 登录响应缺少 accessToken")
	}
	*b.api.token = result.AccessToken
	return nil
}

func (b nacos3Backend) NamespaceList() (json.RawMessage, error) {
	return b.request(http.MethodGet, nacos3NamespacePath+"/list", nil, nil)
}

func (b nacos3Backend) NamespaceGet(id string) (json.RawMessage, error) {
	return b.request(http.MethodGet, nacos3NamespacePath, url.Values{"namespaceId": {id}}, nil)
}

func (b nacos3Backend) NamespaceWrite(op string, value NamespaceInput) error {
	params := url.Values{"namespaceId": {value.ID}}
	var method string
	switch op {
	case "create", "update":
		method = http.MethodPost
		if op == "update" {
			method = http.MethodPut
		}
		params.Set("namespaceName", value.Name)
		params.Set("namespaceDesc", value.Description)
		return b.writeBool(method, nacos3NamespacePath, nil, params)
	case "delete":
		return b.writeBool(http.MethodDelete, nacos3NamespacePath, params, nil)
	default:
		return fmt.Errorf("不支持的命名空间操作 %q", op)
	}
}

func (b nacos3Backend) ConfigList(q ConfigListInput) (json.RawMessage, error) {
	params := nacos3ConfigParams(q.ConfigKey)
	params.Set("search", "accurate")
	params.Set("pageNo", strconv.Itoa(q.Page))
	params.Set("pageSize", strconv.Itoa(q.Size))
	return b.request(http.MethodGet, nacos3ConfigPath+"/list", params, nil)
}

func (b nacos3Backend) ConfigGet(key ConfigKey) (string, error) {
	data, err := b.request(http.MethodGet, nacos3ConfigPath, nacos3ConfigParams(key), nil)
	if err != nil {
		return "", err
	}
	result, err := decode[struct {
		Content *string `json:"content"`
	}](data)
	if err != nil {
		return "", fmt.Errorf("读取 Nacos 配置响应: %w", err)
	}
	if result.Content == nil {
		return "", fmt.Errorf("Nacos 配置响应缺少 content")
	}
	return *result.Content, nil
}

func (b nacos3Backend) ConfigSet(key ConfigKey, content, kind string) error {
	form := nacos3ConfigParams(key)
	form.Set("content", content)
	if kind != "" {
		form.Set("type", kind)
	}
	return b.writeBool(http.MethodPost, nacos3ConfigPath, nil, form)
}

func (b nacos3Backend) ConfigDelete(key ConfigKey) error {
	return b.writeBool(http.MethodDelete, nacos3ConfigPath, nacos3ConfigParams(key), nil)
}

func (b nacos3Backend) ServiceList(q ServiceListInput) (json.RawMessage, error) {
	params := url.Values{
		"namespaceId":    {q.Namespace},
		"groupNameParam": {q.Group},
		"pageNo":         {strconv.Itoa(q.Page)},
		"pageSize":       {strconv.Itoa(q.Size)},
	}
	return b.request(http.MethodGet, nacos3ServicePath+"/list", params, nil)
}

func (b nacos3Backend) ServiceGet(key ServiceKey) (json.RawMessage, error) {
	return b.request(http.MethodGet, nacos3ServicePath, nacos3ServiceParams(key), nil)
}

func (b nacos3Backend) ServiceWrite(op string, key ServiceKey) error {
	params := nacos3ServiceParams(key)
	var data json.RawMessage
	var err error
	switch op {
	case "create":
		data, err = b.request(http.MethodPost, nacos3ServicePath, nil, params)
	case "delete":
		data, err = b.request(http.MethodDelete, nacos3ServicePath, params, nil)
	default:
		return fmt.Errorf("不支持的服务操作 %q", op)
	}
	if err != nil {
		return err
	}
	result, err := decode[string](data)
	if err != nil || result != "ok" {
		return fmt.Errorf("Nacos 未确认服务%s成功", op)
	}
	return nil
}

func (b nacos3Backend) InstanceList(key ServiceKey) (json.RawMessage, error) {
	detail, err := b.ServiceGet(key)
	service, err := responseValue[struct {
		Clusters map[string]json.RawMessage `json:"clusterMap"`
	}](detail, err)
	if err != nil {
		return nil, err
	}
	// 3.0 的实例接口一次只返回一个集群，空服务的默认集群也可能不存在。
	clusters := make([]string, 0, len(service.Clusters))
	for name := range service.Clusters {
		clusters = append(clusters, name)
	}
	slices.Sort(clusters)
	instances := []json.RawMessage{}
	params := nacos3ServiceParams(key)
	for _, cluster := range clusters {
		params.Set("clusterName", cluster)
		data, err := b.request(http.MethodGet, nacos3InstancePath, params, nil)
		items, err := responseValue[[]json.RawMessage](data, err)
		if err != nil {
			return nil, err
		}
		instances = append(instances, items...)
	}
	return json.Marshal(instances)
}

func (b nacos3Backend) request(method, path string, query, form url.Values) (json.RawMessage, error) {
	body, err := b.api.request(method, path, query, form)
	if err != nil {
		return nil, err
	}
	result, err := decode[nacos3Result](body)
	if err != nil {
		return nil, fmt.Errorf("读取 Nacos 响应: %w", err)
	}
	if result.Code == nil {
		return nil, fmt.Errorf("Nacos 响应缺少 code")
	}
	if *result.Code != 0 {
		return nil, fmt.Errorf("Nacos 错误 %d: %s", *result.Code, result.Message)
	}
	if len(result.Data) == 0 {
		return nil, fmt.Errorf("Nacos 响应缺少 data")
	}
	return result.Data, nil
}

func (b nacos3Backend) writeBool(method, path string, query, form url.Values) error {
	data, err := b.request(method, path, query, form)
	if err != nil {
		return err
	}
	return requireTrue(data)
}

func nacos3ConfigParams(key ConfigKey) url.Values {
	return url.Values{
		"namespaceId": {key.Namespace},
		"groupName":   {key.Group},
		"dataId":      {key.DataID},
	}
}

func nacos3ServiceParams(key ServiceKey) url.Values {
	return url.Values{
		"namespaceId": {key.Namespace},
		"groupName":   {key.Group},
		"serviceName": {key.Name},
	}
}
