package ceph

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"config_path": {
				DefaultFunc: schema.EnvDefaultFunc("CEPH_CONF", nil),
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Path to the ceph config. Can also be set with the `CEPH_CONF` environment variable.",
			},
			"entity": {
				DefaultFunc: schema.EnvDefaultFunc("CEPH_ENTITY", nil),
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The cephx entity to use to connect to Ceph (i.e.: client.admin). Can also be set with the `CEPH_ENTITY` environment variable.",
			},
			"cluster": {
				DefaultFunc: schema.EnvDefaultFunc("CEPH_CLUSTER", "ceph"),
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The name of the Ceph cluster to use. Can also be set with the `CEPH_CLUSTER` environment variable.",
			},
			"keyring": {
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("CEPH_KEYRING", nil),
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The actual keyring (not a path to a file) to use to connect to Ceph. Can also be set with the `CEPH_KEYRING` environment variable.",
			},
			"key": {
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("CEPH_KEY", nil),
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The actual key (not a path to a file) to use to connect to Ceph. Can also be set with the `CEPH_KEY` environment variable.",
			},
			"mon_host": {
				DefaultFunc: schema.EnvDefaultFunc("CEPH_MON_HOST", nil),
				Type:        schema.TypeString,
				Optional:    true,
				Description: "List of mon to connect to Ceph. Can also be set with the `CEPH_MON_HOST` environment variable.",
			},
		},
		DataSourcesMap: map[string]*schema.Resource{
			"ceph_auth": dataSourceAuth(),
		},
		ResourcesMap: map[string]*schema.Resource{
			"ceph_wait_online": resourceWaitOnline(),
			"ceph_auth":        resourceAuth(),
		},
		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(d *schema.ResourceData) (interface{}, error) {
	config := &Config{
		ConfigPath: d.Get("config_path").(string),
		Entity:     d.Get("entity").(string),
		Cluster:    d.Get("cluster").(string),
		Keyring:    d.Get("keyring").(string),
		Key:        d.Get("key").(string),
		MonHost:    d.Get("mon_host").(string),
	}

	_, err := config.GetCephConnection()
	return config, err
}
