package database

import (
	"testing"

	"github.com/borderzero/border0-go/types/service"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testDatabaseSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"database_configuration": {
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"service_type":        {Type: schema.TypeString, Optional: true},
					"protocol":            {Type: schema.TypeString, Optional: true},
					"hostname":            {Type: schema.TypeString, Optional: true},
					"port":                {Type: schema.TypeInt, Optional: true},
					"database_name":       {Type: schema.TypeString, Optional: true},
					"authentication_type": {Type: schema.TypeString, Optional: true},
					"username":            {Type: schema.TypeString, Optional: true},
					"password":            {Type: schema.TypeString, Optional: true},
				},
			},
		},
	}
}

func TestToUpstreamConfig_StandardMssql(t *testing.T) {
	tests := []struct {
		name     string
		authType string
		check    func(t *testing.T, config *service.StandardDatabaseServiceConfiguration)
	}{
		{
			name:     "sql_authentication",
			authType: service.DatabaseAuthenticationTypeSqlAuthentication,
			check: func(t *testing.T, config *service.StandardDatabaseServiceConfiguration) {
				require.NotNil(t, config.SqlAuthentication)
				assert.Equal(t, "sa", config.SqlAuthentication.Username)
				assert.Equal(t, "secret", config.SqlAuthentication.Password)
				assert.Nil(t, config.Kerberos)
			},
		},
		{
			name:     "kerberos",
			authType: service.DatabaseAuthenticationTypeKerberos,
			check: func(t *testing.T, config *service.StandardDatabaseServiceConfiguration) {
				require.NotNil(t, config.Kerberos)
				assert.Equal(t, "sa", config.Kerberos.Username)
				assert.Equal(t, "secret", config.Kerberos.Password)
				assert.Nil(t, config.SqlAuthentication)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, testDatabaseSchema(), map[string]any{
				"database_configuration": []any{
					map[string]any{
						"service_type":        service.DatabaseServiceTypeStandard,
						"protocol":            service.DatabaseProtocolSqlserver,
						"hostname":            "mssql.example.com",
						"port":                1433,
						"database_name":       "appdb",
						"authentication_type": test.authType,
						"username":            "sa",
						"password":            "secret",
					},
				},
			})

			config := &service.DatabaseServiceConfiguration{}
			diags := ToUpstreamConfig(d, config)
			require.False(t, diags.HasError(), "unexpected error: %v", diags)

			require.NotNil(t, config.Standard)
			std := config.Standard
			assert.Equal(t, test.authType, std.AuthenticationType)
			assert.Equal(t, service.DatabaseProtocolSqlserver, std.DatabaseProtocol)
			assert.Equal(t, "mssql.example.com", std.Hostname)
			assert.Equal(t, uint16(1433), std.Port)
			assert.Equal(t, "appdb", std.DatabaseName)
			assert.Nil(t, std.UsernameAndPasswordAuth)
			assert.Nil(t, std.TlsAuth)
			test.check(t, std)

			// the resulting config must pass the SDK's own validation
			require.NoError(t, config.Validate())
		})
	}
}

func TestFromUpstreamConfig_StandardMssql(t *testing.T) {
	creds := service.UsernameAndPassword{Username: "sa", Password: "secret"}

	tests := []struct {
		name   string
		config *service.StandardDatabaseServiceConfiguration
	}{
		{
			name: "sql_authentication",
			config: &service.StandardDatabaseServiceConfiguration{
				AuthenticationType: service.DatabaseAuthenticationTypeSqlAuthentication,
				SqlAuthentication:  &service.DatabaseSqlAuthConfiguration{UsernameAndPassword: creds},
			},
		},
		{
			name: "kerberos",
			config: &service.StandardDatabaseServiceConfiguration{
				AuthenticationType: service.DatabaseAuthenticationTypeKerberos,
				Kerberos:           &service.DatabaseKerberosAuthConfiguration{UsernameAndPassword: creds},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.config.DatabaseProtocol = service.DatabaseProtocolSqlserver
			test.config.HostnameAndPort = service.HostnameAndPort{Hostname: "mssql.example.com", Port: 1433}
			test.config.DatabaseName = "appdb"

			d := schema.TestResourceDataRaw(t, testDatabaseSchema(), map[string]any{})
			diags := FromUpstreamConfig(d, &service.DatabaseServiceConfiguration{
				DatabaseServiceType: service.DatabaseServiceTypeStandard,
				Standard:            test.config,
			})
			require.False(t, diags.HasError(), "unexpected error: %v", diags)

			assert.Equal(t, service.DatabaseServiceTypeStandard, d.Get("database_configuration.0.service_type"))
			assert.Equal(t, test.config.AuthenticationType, d.Get("database_configuration.0.authentication_type"))
			assert.Equal(t, service.DatabaseProtocolSqlserver, d.Get("database_configuration.0.protocol"))
			assert.Equal(t, "mssql.example.com", d.Get("database_configuration.0.hostname"))
			assert.Equal(t, 1433, d.Get("database_configuration.0.port"))
			assert.Equal(t, "appdb", d.Get("database_configuration.0.database_name"))
			assert.Equal(t, "sa", d.Get("database_configuration.0.username"))
			assert.Equal(t, "secret", d.Get("database_configuration.0.password"))
		})
	}
}

func TestFromUpstreamConfig_StandardMssql_MissingAuthConfig(t *testing.T) {
	for _, authType := range []string{
		service.DatabaseAuthenticationTypeSqlAuthentication,
		service.DatabaseAuthenticationTypeKerberos,
	} {
		t.Run(authType, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, testDatabaseSchema(), map[string]any{})
			diags := FromUpstreamConfig(d, &service.DatabaseServiceConfiguration{
				DatabaseServiceType: service.DatabaseServiceTypeStandard,
				Standard: &service.StandardDatabaseServiceConfiguration{
					DatabaseProtocol:   service.DatabaseProtocolSqlserver,
					AuthenticationType: authType,
				},
			})
			assert.True(t, diags.HasError())
		})
	}
}
