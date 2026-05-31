package resource

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/yaml"
)

type Kubeconfig struct {
	APIVersion     string                 `yaml:"apiVersion" json:"apiVersion"`
	Kind           string                 `yaml:"kind" json:"kind"`
	CurrentContext string                 `yaml:"current-context" json:"current-context"`
	Contexts       []ContextEntry         `yaml:"contexts" json:"contexts"`
	Clusters       []ClusterEntry         `yaml:"clusters" json:"clusters"`
	Users          []UserEntry            `yaml:"users" json:"users"`
	Extensions     map[string]interface{} `yaml:"extensions,omitempty" json:"extensions,omitempty"`
}

type ContextEntry struct {
	Name    string        `yaml:"name" json:"name"`
	Context ContextDetail `yaml:"context" json:"context"`
}

type ContextDetail struct {
	Cluster   string `yaml:"cluster" json:"cluster"`
	Namespace string `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	User      string `yaml:"user,omitempty" json:"user,omitempty"`
}

type ClusterEntry struct {
	Name    string        `yaml:"name" json:"name"`
	Cluster ClusterDetail `yaml:"cluster" json:"cluster"`
}

type ClusterDetail struct {
	Server                   string `yaml:"server" json:"server"`
	CertificateAuthorityData string `yaml:"certificate-authority-data,omitempty" json:"certificate-authority-data,omitempty"`
	InsecureSkipTLSVerify    bool   `yaml:"insecure-skip-tls-verify,omitempty" json:"insecure-skip-tls-verify,omitempty"`
}

type UserEntry struct {
	Name string     `yaml:"name" json:"name"`
	User UserDetail `yaml:"user" json:"user"`
}

type UserDetail struct {
	ClientCertificateData string `yaml:"client-certificate-data,omitempty" json:"client-certificate-data,omitempty"`
	ClientKeyData         string `yaml:"client-key-data,omitempty" json:"client-key-data,omitempty"`
	Token                 string `yaml:"token,omitempty" json:"token,omitempty"`
	Username              string `yaml:"username,omitempty" json:"username,omitempty"`
	Password              string `yaml:"password,omitempty" json:"password,omitempty"`
}

type K8sClient struct {
	httpClient *http.Client
	apiHost    string
	user       *UserDetail
}

func (c *K8sClient) APIHost() string {
	return c.apiHost
}

func (c *K8sClient) RawGet(ctx context.Context, url string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.doRequest(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func (c *K8sClient) RawPost(ctx context.Context, url string, payload []byte) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.doRequest(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func NewK8sClient(kubeconfig string) (*K8sClient, error) {
	data, err := os.ReadFile(kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("read kubeconfig: %w", err)
	}

	kc := &Kubeconfig{}
	if err := yaml.Unmarshal(data, kc); err != nil {
		return nil, fmt.Errorf("parse kubeconfig: %w", err)
	}

	return buildK8sClient(kc)
}

func NewK8sClientFromContent(content string) (*K8sClient, error) {
	kc := &Kubeconfig{}
	if err := yaml.Unmarshal([]byte(content), kc); err != nil {
		return nil, fmt.Errorf("parse kubeconfig content: %w", err)
	}

	return buildK8sClient(kc)
}

func buildK8sClient(kc *Kubeconfig) (*K8sClient, error) {
	var cluster *ClusterDetail
	var user *UserDetail

	for _, c := range kc.Contexts {
		if c.Name == kc.CurrentContext {
			for _, cl := range kc.Clusters {
				if cl.Name == c.Context.Cluster {
					cluster = &cl.Cluster
					break
				}
			}
			for _, u := range kc.Users {
				if u.Name == c.Context.User {
					user = &u.User
					break
				}
			}
			break
		}
	}

	if cluster == nil {
		return nil, fmt.Errorf("cluster not found for context %q", kc.CurrentContext)
	}

	tlsConfig := &tls.Config{
		InsecureSkipVerify: cluster.InsecureSkipTLSVerify,
	}

	if cluster.CertificateAuthorityData != "" {
		caCert, err := decodeBase64Data(cluster.CertificateAuthorityData)
		if err == nil {
			caCertPool := x509.NewCertPool()
			if caCertPool.AppendCertsFromPEM(caCert) {
				tlsConfig.RootCAs = caCertPool
			}
		}
	}

	if user != nil {
		if user.ClientCertificateData != "" && user.ClientKeyData != "" {
			certData, err := decodeBase64Data(user.ClientCertificateData)
			if err != nil {
				return nil, fmt.Errorf("decode client cert: %w", err)
			}
			keyData, err := decodeBase64Data(user.ClientKeyData)
			if err != nil {
				return nil, fmt.Errorf("decode client key: %w", err)
			}
			cert, err := tls.X509KeyPair(certData, keyData)
			if err == nil {
				tlsConfig.Certificates = []tls.Certificate{cert}
			}
		}
	}

	transport := &http.Transport{TLSClientConfig: tlsConfig}
	httpClient := &http.Client{Transport: transport}

	return &K8sClient{
		httpClient: httpClient,
		apiHost:    cluster.Server,
		user:       user,
	}, nil
}

func (c *K8sClient) auth(req *http.Request) {
	if c.user == nil {
		return
	}
	if c.user.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.user.Token)
	} else if c.user.Username != "" && c.user.Password != "" {
		req.SetBasicAuth(c.user.Username, c.user.Password)
	}
}

func (c *K8sClient) doRequest(req *http.Request) (*http.Response, error) {
	c.auth(req)
	req.Header.Set("Accept", "application/json")
	return c.httpClient.Do(req)
}

func (c *K8sClient) Get(ctx context.Context, obj *unstructured.Unstructured) (*unstructured.Unstructured, error) {
	url := c.resourceURL(obj)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.NewNotFound(schema.GroupResource{
			Group:    obj.GroupVersionKind().Group,
			Resource: resourceName(obj.GetKind()),
		}, obj.GetName())
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GET %s: %d %s", url, resp.StatusCode, string(body))
	}

	result := &unstructured.Unstructured{}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return result, nil
}

func (c *K8sClient) Create(ctx context.Context, obj *unstructured.Unstructured) error {
	url := c.resourceListURL(obj)
	body, err := obj.MarshalJSON()
	if err != nil {
		return fmt.Errorf("marshal object: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.doRequest(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("POST %s: %d %s", url, resp.StatusCode, string(body))
	}
	return nil
}

func (c *K8sClient) Patch(ctx context.Context, obj *unstructured.Unstructured) error {
	url := c.resourceURL(obj) + "?fieldManager=polarisdata&force=true"
	body, err := obj.MarshalJSON()
	if err != nil {
		return fmt.Errorf("marshal object: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PATCH", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/apply-patch+yaml")

	resp, err := c.doRequest(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PATCH %s: %d %s", url, resp.StatusCode, string(body))
	}
	return nil
}

func (c *K8sClient) Delete(ctx context.Context, obj *unstructured.Unstructured) error {
	url := c.resourceURL(obj)
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 && resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("DELETE %s: %d %s", url, resp.StatusCode, string(body))
	}
	return nil
}

func (c *K8sClient) resourceURL(obj *unstructured.Unstructured) string {
	return c.resourceListURL(obj) + "/" + obj.GetName()
}

func (c *K8sClient) resourceListURL(obj *unstructured.Unstructured) string {
	gvk := obj.GroupVersionKind()
	base := strings.TrimRight(c.apiHost, "/")

	if gvk.Group == "" {
		base += "/api/" + gvk.Version
	} else {
		base += "/apis/" + gvk.Group + "/" + gvk.Version
	}

	ns := obj.GetNamespace()
	if ns != "" {
		base += "/namespaces/" + ns
	}

	base += "/" + resourceName(gvk.Kind)
	return base
}

func resourceName(kind string) string {
	return strings.ToLower(kind) + "s"
}

func decodeBase64Data(data string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(data)
}
