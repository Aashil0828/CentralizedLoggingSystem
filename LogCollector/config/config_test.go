package config

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func resetSingleton() {
	configInstance = nil
	loadOnce = sync.Once{}
}

func TestConfigValidateDefaults(t *testing.T) {
	configuration := &Config{}
	configuration.buildBlacklistMaps()

	err := configuration.validate()
	if err != nil {
		t.Fatalf("validate returned error: %v", err)
	}

	if configuration.WorkerCount != 4 {
		t.Errorf("Expected WorkerCount default 4, got %d", configuration.WorkerCount)
	}
	if configuration.ChannelBufferSize != 1000 {
		t.Errorf("Expected ChannelBufferSize default 1000, got %d", configuration.ChannelBufferSize)
	}
	if configuration.TCPPort != 5514 {
		t.Errorf("Expected TCPPort default 5514, got %d", configuration.TCPPort)
	}
	if configuration.UDPPort != 5515 {
		t.Errorf("Expected UDPPort default 5515, got %d", configuration.UDPPort)
	}
	if configuration.CentralLoggingURL != "http://localhost:8085" {
		t.Errorf("Expected CentralLoggingURL default 'http://localhost:8085', got %q", configuration.CentralLoggingURL)
	}
	if configuration.ForwardTimeout != 5000 {
		t.Errorf("Expected ForwardTimeout default 5000, got %d", configuration.ForwardTimeout)
	}
	if configuration.SubmitTimeoutMs != 100 {
		t.Errorf("Expected SubmitTimeoutMs default 100, got %d", configuration.SubmitTimeoutMs)
	}
	if configuration.BatchSize != 100 {
		t.Errorf("Expected BatchSize default 100, got %d", configuration.BatchSize)
	}
	if configuration.BatchFlushTimeoutMs != 5000 {
		t.Errorf("Expected BatchFlushTimeoutMs default 5000, got %d", configuration.BatchFlushTimeoutMs)
	}
}

func TestConfigValidatePreservesSetValues(t *testing.T) {
	configuration := &Config{
		WorkerCount:         8,
		ChannelBufferSize:   2000,
		TCPPort:             6514,
		UDPPort:             6515,
		CentralLoggingURL:   "http://custom:9090",
		ForwardTimeout:      10000,
		SubmitTimeoutMs:     200,
		BatchSize:           50,
		BatchFlushTimeoutMs: 3000,
	}
	configuration.buildBlacklistMaps()

	err := configuration.validate()
	if err != nil {
		t.Fatalf("validate returned error: %v", err)
	}

	if configuration.WorkerCount != 8 {
		t.Errorf("Expected WorkerCount 8, got %d", configuration.WorkerCount)
	}
	if configuration.ChannelBufferSize != 2000 {
		t.Errorf("Expected ChannelBufferSize 2000, got %d", configuration.ChannelBufferSize)
	}
	if configuration.TCPPort != 6514 {
		t.Errorf("Expected TCPPort 6514, got %d", configuration.TCPPort)
	}
}

func TestConfigBuildBlacklistMaps(t *testing.T) {
	configuration := &Config{
		BlacklistedUsernames: []string{"admin", "root", "test"},
		BlacklistedIPs:       []string{"192.168.1.100", "10.0.0.50"},
	}

	configuration.buildBlacklistMaps()

	if len(configuration.blacklistedUsernameMap) != 3 {
		t.Errorf("Expected 3 usernames in map, got %d", len(configuration.blacklistedUsernameMap))
	}
	for _, username := range configuration.BlacklistedUsernames {
		if _, exists := configuration.blacklistedUsernameMap[username]; !exists {
			t.Errorf("Username %q not found in map", username)
		}
	}

	if len(configuration.blacklistedIPMap) != 2 {
		t.Errorf("Expected 2 IPs in map, got %d", len(configuration.blacklistedIPMap))
	}
	for _, ip := range configuration.BlacklistedIPs {
		if _, exists := configuration.blacklistedIPMap[ip]; !exists {
			t.Errorf("IP %q not found in map", ip)
		}
	}
}

func TestConfigIsUsernameBlacklisted(t *testing.T) {
	configuration := &Config{
		BlacklistedUsernames: []string{"admin", "root"},
	}
	configuration.buildBlacklistMaps()

	testCases := []struct {
		username string
		expected bool
	}{
		{"admin", true},
		{"root", true},
		{"user", false},
		{"", false},
	}

	for _, testCase := range testCases {
		result := configuration.IsUsernameBlacklisted(testCase.username)
		if result != testCase.expected {
			t.Errorf("IsUsernameBlacklisted(%q) = %v, expected %v", testCase.username, result, testCase.expected)
		}
	}
}

func TestConfigIsIPBlacklisted(t *testing.T) {
	configuration := &Config{
		BlacklistedIPs: []string{"192.168.1.100", "10.0.0.50"},
	}
	configuration.buildBlacklistMaps()

	testCases := []struct {
		ipAddress string
		expected  bool
	}{
		{"192.168.1.100", true},
		{"10.0.0.50", true},
		{"192.168.1.101", false},
		{"", false},
	}

	for _, testCase := range testCases {
		result := configuration.IsIPBlacklisted(testCase.ipAddress)
		if result != testCase.expected {
			t.Errorf("IsIPBlacklisted(%q) = %v, expected %v", testCase.ipAddress, result, testCase.expected)
		}
	}
}

func TestConfigAddBlacklistedUsername(t *testing.T) {
	configuration := &Config{
		BlacklistedUsernames: []string{"admin"},
	}
	configuration.buildBlacklistMaps()

	configuration.AddBlacklistedUsername("newuser")

	if !configuration.IsUsernameBlacklisted("newuser") {
		t.Error("Expected 'newuser' to be blacklisted after adding")
	}
	if len(configuration.BlacklistedUsernames) != 2 {
		t.Errorf("Expected 2 usernames in slice, got %d", len(configuration.BlacklistedUsernames))
	}
}

func TestConfigAddBlacklistedIP(t *testing.T) {
	configuration := &Config{
		BlacklistedIPs: []string{"192.168.1.100"},
	}
	configuration.buildBlacklistMaps()

	configuration.AddBlacklistedIP("10.0.0.100")

	if !configuration.IsIPBlacklisted("10.0.0.100") {
		t.Error("Expected '10.0.0.100' to be blacklisted after adding")
	}
	if len(configuration.BlacklistedIPs) != 2 {
		t.Errorf("Expected 2 IPs in slice, got %d", len(configuration.BlacklistedIPs))
	}
}

func TestLoadValidConfig(t *testing.T) {
	resetSingleton()

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")

	configContent := `{
		"worker_count": 4,
		"channel_buffer_size": 1000,
		"tcp_port": 5514,
		"udp_port": 5515,
		"central_logging_url": "http://localhost:8085",
		"blacklisted_usernames": ["admin"],
		"blacklisted_ips": ["192.168.1.100"]
	}`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	config, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if config == nil {
		t.Fatal("Load returned nil config")
	}

	if config.WorkerCount != 4 {
		t.Errorf("Expected WorkerCount 4, got %d", config.WorkerCount)
	}
}

func TestLoadFileNotFound(t *testing.T) {
	resetSingleton()

	_, err := Load("/nonexistent/path/config.json")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	resetSingleton()

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "invalid.json")

	if err := os.WriteFile(configPath, []byte("not valid json"), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestConfigSave(t *testing.T) {
	configuration := &Config{
		WorkerCount:          4,
		ChannelBufferSize:    1000,
		TCPPort:              5514,
		UDPPort:              5515,
		CentralLoggingURL:    "http://localhost:8085",
		BlacklistedUsernames: []string{"admin"},
		BlacklistedIPs:       []string{"192.168.1.100"},
	}
	configuration.buildBlacklistMaps()

	tempDir := t.TempDir()
	savePath := filepath.Join(tempDir, "saved_config.json")

	err := configuration.Save(savePath)
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	data, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("Failed to read saved config: %v", err)
	}

	if len(data) == 0 {
		t.Error("Saved config file is empty")
	}
}

func TestGetReturnsInstance(t *testing.T) {
	resetSingleton()

	if Get() != nil {
		t.Error("Expected Get to return nil before loading")
	}

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	configContent := `{"worker_count": 4}`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	_, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if Get() == nil {
		t.Error("Expected Get to return config instance after loading")
	}
}

func TestConfigEmptyBlacklists(t *testing.T) {
	configuration := &Config{}
	configuration.buildBlacklistMaps()

	if configuration.IsUsernameBlacklisted("anyuser") {
		t.Error("Expected no username to be blacklisted with empty blacklist")
	}
	if configuration.IsIPBlacklisted("1.2.3.4") {
		t.Error("Expected no IP to be blacklisted with empty blacklist")
	}
}

func TestConfigSaveInvalidPath(t *testing.T) {
	configuration := &Config{
		WorkerCount: 4,
	}
	configuration.buildBlacklistMaps()

	err := configuration.Save("/nonexistent/directory/config.json")
	if err == nil {
		t.Error("Expected error for invalid save path")
	}
}

func TestConfigAddBlacklistedUsernameToExistingMap(t *testing.T) {
	configuration := &Config{}
	configuration.buildBlacklistMaps()

	configuration.AddBlacklistedUsername("user1")
	configuration.AddBlacklistedUsername("user2")

	if !configuration.IsUsernameBlacklisted("user1") {
		t.Error("Expected user1 to be blacklisted")
	}
	if !configuration.IsUsernameBlacklisted("user2") {
		t.Error("Expected user2 to be blacklisted")
	}
}

func TestConfigAddBlacklistedIPToExistingMap(t *testing.T) {
	configuration := &Config{}
	configuration.buildBlacklistMaps()

	configuration.AddBlacklistedIP("1.1.1.1")
	configuration.AddBlacklistedIP("2.2.2.2")

	if !configuration.IsIPBlacklisted("1.1.1.1") {
		t.Error("Expected 1.1.1.1 to be blacklisted")
	}
	if !configuration.IsIPBlacklisted("2.2.2.2") {
		t.Error("Expected 2.2.2.2 to be blacklisted")
	}
}

func TestConfigAddBlacklistedUsernameToNilMap(t *testing.T) {
	configuration := &Config{}
	// Don't call buildBlacklistMaps - maps are nil

	configuration.AddBlacklistedUsername("user1")

	if !configuration.IsUsernameBlacklisted("user1") {
		t.Error("Expected user1 to be blacklisted after adding to nil map")
	}
}

func TestConfigAddBlacklistedIPToNilMap(t *testing.T) {
	configuration := &Config{}
	// Don't call buildBlacklistMaps - maps are nil

	configuration.AddBlacklistedIP("1.1.1.1")

	if !configuration.IsIPBlacklisted("1.1.1.1") {
		t.Error("Expected 1.1.1.1 to be blacklisted after adding to nil map")
	}
}

func TestLoadSingletonBehavior(t *testing.T) {
	resetSingleton()

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	configContent := `{"worker_count": 4}`

	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	config1, err := Load(configPath)
	if err != nil {
		t.Fatalf("First Load returned error: %v", err)
	}

	// Second load should return same instance
	config2, err := Load(configPath)
	if err != nil {
		t.Fatalf("Second Load returned error: %v", err)
	}

	if config1 != config2 {
		t.Error("Expected Load to return same singleton instance")
	}
}

