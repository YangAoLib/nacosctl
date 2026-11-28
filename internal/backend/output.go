package backend

import (
	"encoding/json"
	"strings"
)

type resourcePage[T any] struct {
	Page  int `json:"page"`
	Size  int `json:"size"`
	Total int `json:"total"`
	Items []T `json:"items"`
}

type namespaceView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type namespaceWire struct {
	ID          string `json:"namespace"`
	Name        string `json:"namespaceShowName"`
	Description string `json:"namespaceDesc"`
}

func (n namespaceWire) view() namespaceView {
	return namespaceView{publicNamespace(n.ID), n.Name, n.Description}
}

func NamespaceListOutput(data json.RawMessage, err error) ([]namespaceView, error) {
	items, err := responseValue[[]namespaceWire](data, err)
	out := make([]namespaceView, 0, len(items))
	for _, item := range items {
		out = append(out, item.view())
	}
	return out, err
}

func NamespaceOutput(data json.RawMessage, err error) (namespaceView, error) {
	item, err := responseValue[namespaceWire](data, err)
	return item.view(), err
}

type configView struct {
	Namespace string `json:"namespace"`
	Group     string `json:"group"`
	DataID    string `json:"dataId"`
	MD5       string `json:"md5"`
}

func ConfigListOutput(query ConfigListInput, data json.RawMessage, err error) (resourcePage[configView], error) {
	wire, err := responseValue[struct {
		Total int `json:"totalCount"`
		Items []struct {
			Group     string `json:"group"`
			GroupName string `json:"groupName"`
			DataID    string `json:"dataId"`
			MD5       string `json:"md5"`
		} `json:"pageItems"`
	}](data, err)
	out := resourcePage[configView]{query.Page, query.Size, wire.Total, make([]configView, 0, len(wire.Items))}
	for _, item := range wire.Items {
		group := item.GroupName
		if group == "" {
			group = item.Group
		}
		out.Items = append(out.Items, configView{publicNamespace(query.Namespace), group, item.DataID, item.MD5})
	}
	return out, err
}

type serviceView struct {
	Namespace string `json:"namespace"`
	Group     string `json:"group"`
	Name      string `json:"name"`
}

type serviceDetailView struct {
	serviceView
	Metadata         map[string]string `json:"metadata"`
	ProtectThreshold float64           `json:"protectThreshold"`
}

func ServiceListOutput(query ServiceListInput, data json.RawMessage, err error) (resourcePage[serviceView], error) {
	wire, err := responseValue[struct {
		Total int      `json:"totalCount"`
		Count int      `json:"count"`
		Names []string `json:"doms"`
		Items []struct {
			Name  string `json:"name"`
			Group string `json:"groupName"`
		} `json:"pageItems"`
	}](data, err)
	out := resourcePage[serviceView]{query.Page, query.Size, wire.Total + wire.Count, make([]serviceView, 0, len(wire.Items)+len(wire.Names))}
	namespace := publicNamespace(query.Namespace)
	for _, item := range wire.Items {
		out.Items = append(out.Items, serviceView{namespace, item.Group, item.Name})
	}
	for _, name := range wire.Names {
		out.Items = append(out.Items, serviceView{namespace, query.Group, name})
	}
	return out, err
}

func ServiceOutput(key ServiceKey, data json.RawMessage, err error) (serviceDetailView, error) {
	wire, err := responseValue[struct {
		Metadata         map[string]string `json:"metadata"`
		ProtectThreshold float64           `json:"protectThreshold"`
	}](data, err)
	if wire.Metadata == nil {
		wire.Metadata = map[string]string{}
	}
	return serviceDetailView{serviceView{publicNamespace(key.Namespace), key.Group, key.Name}, wire.Metadata, wire.ProtectThreshold}, err
}

type instanceView struct {
	IP        string            `json:"ip"`
	Port      int               `json:"port"`
	Cluster   string            `json:"cluster"`
	Healthy   bool              `json:"healthy"`
	Enabled   bool              `json:"enabled"`
	Ephemeral bool              `json:"ephemeral"`
	Weight    float64           `json:"weight"`
	Metadata  map[string]string `json:"metadata"`
}

func InstanceListOutput(data json.RawMessage, err error) ([]instanceView, error) {
	type instanceWire struct {
		instanceView
		ClusterName string `json:"clusterName"`
	}
	var items []instanceWire
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
		wire, decodeErr := decode[struct {
			Hosts []instanceWire `json:"hosts"`
		}](data)
		items, err = wire.Hosts, decodeErr
	} else {
		items, err = decode[[]instanceWire](data)
	}
	out := make([]instanceView, 0, len(items))
	for _, item := range items {
		item.Cluster = item.ClusterName
		if item.Metadata == nil {
			item.Metadata = map[string]string{}
		}
		out = append(out, item.instanceView)
	}
	return out, err
}

func responseValue[T any](data json.RawMessage, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}
	return decode[T](data)
}

func publicNamespace(id string) string {
	if id == "" {
		return "public"
	}
	return id
}
