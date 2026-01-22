/*
Sonatype OSS Index

Testing Configuration

*/

package ossindex

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ossindex "github.com/sonatype-nexus-community/ossindex-api-client-go"
)

func TestNewConfiguration(t *testing.T) {
	t.Run("Default configuration uses ossindex.sonatype.org", func(t *testing.T) {
		cfg := ossindex.NewConfiguration()

		require.NotNil(t, cfg)
		require.NotNil(t, cfg.Servers)
		require.Len(t, cfg.Servers, 1)
		assert.Equal(t, "https://ossindex.sonatype.org", cfg.Servers[0].URL)
	})
}

func TestSetOSSIndexURL(t *testing.T) {
	t.Run("SetOSSIndexURL overrides default URL", func(t *testing.T) {
		cfg := ossindex.NewConfiguration()
		customURL := "https://custom.ossindex.example.com"

		cfg.SetOSSIndexURL(customURL)

		require.NotNil(t, cfg.Servers)
		require.Len(t, cfg.Servers, 1)
		assert.Equal(t, customURL, cfg.Servers[0].URL)
		assert.Equal(t, "Custom OSS Index server", cfg.Servers[0].Description)
	})

	t.Run("SetOSSIndexURL replaces existing server configuration", func(t *testing.T) {
		cfg := ossindex.NewConfiguration()
		firstURL := "https://first.example.com"
		secondURL := "https://second.example.com"

		cfg.SetOSSIndexURL(firstURL)
		assert.Equal(t, firstURL, cfg.Servers[0].URL)

		cfg.SetOSSIndexURL(secondURL)
		require.Len(t, cfg.Servers, 1)
		assert.Equal(t, secondURL, cfg.Servers[0].URL)
	})

	t.Run("SetOSSIndexURL works with localhost", func(t *testing.T) {
		cfg := ossindex.NewConfiguration()
		localURL := "http://localhost:8080"

		cfg.SetOSSIndexURL(localURL)

		assert.Equal(t, localURL, cfg.Servers[0].URL)
	})

	t.Run("SetOSSIndexURL works with IP addresses", func(t *testing.T) {
		cfg := ossindex.NewConfiguration()
		ipURL := "https://192.168.1.100:8443"

		cfg.SetOSSIndexURL(ipURL)

		assert.Equal(t, ipURL, cfg.Servers[0].URL)
	})
}
