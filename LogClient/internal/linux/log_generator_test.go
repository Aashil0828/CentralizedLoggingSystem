package linux

import (
	"strings"
	"testing"
)

func TestNewLogGenerator(t *testing.T) {
	hostname := "test-host"
	generator := NewLogGenerator(hostname)

	if generator == nil {
		t.Fatal("NewLogGenerator returned nil")
	}

	if generator.hostname != hostname {
		t.Errorf("Expected hostname '%s', got '%s'", hostname, generator.hostname)
	}

	if len(generator.usernames) == 0 {
		t.Error("Expected usernames to be populated")
	}

	if generator.random == nil {
		t.Error("Expected random to be initialized")
	}
}

func TestGenerateSyslog(t *testing.T) {
	generator := NewLogGenerator("test-host")

	// Generate multiple syslogs to test randomness
	for i := 0; i < 50; i++ {
		logMessage := generator.GenerateSyslog()

		if logMessage == "" {
			t.Error("GenerateSyslog returned empty string")
		}

		if !strings.HasPrefix(logMessage, "<86> test-host") {
			t.Errorf("Expected log to start with '<86> test-host', got: %s", logMessage)
		}

		// Should contain one of: kernel, CRON, sshd, sudo, login
		hasValidType := strings.Contains(logMessage, "kernel") ||
			strings.Contains(logMessage, "CRON") ||
			strings.Contains(logMessage, "sshd") ||
			strings.Contains(logMessage, "sudo") ||
			strings.Contains(logMessage, "login") ||
			strings.Contains(logMessage, "cron")

		if !hasValidType {
			t.Errorf("Log doesn't contain expected syslog type: %s", logMessage)
		}
	}
}

func TestGenerateKernelLog(t *testing.T) {
	generator := NewLogGenerator("kernel-host")

	for i := 0; i < 20; i++ {
		logMessage := generator.generateKernelLog()

		if !strings.HasPrefix(logMessage, "<86> kernel-host kernel:") {
			t.Errorf("Expected kernel log format, got: %s", logMessage)
		}

		// Should contain timestamp format [number.number]
		if !strings.Contains(logMessage, "[") || !strings.Contains(logMessage, "]") {
			t.Errorf("Expected timestamp in kernel log: %s", logMessage)
		}
	}
}

func TestGenerateCronLog(t *testing.T) {
	generator := NewLogGenerator("cron-host")

	for i := 0; i < 20; i++ {
		logMessage := generator.generateCronLog()

		if !strings.HasPrefix(logMessage, "<86> cron-host") {
			t.Errorf("Expected cron log format, got: %s", logMessage)
		}

		// Should contain CRON or cron
		hasCron := strings.Contains(logMessage, "CRON") || strings.Contains(logMessage, "cron")
		if !hasCron {
			t.Errorf("Expected CRON in log message: %s", logMessage)
		}

		// Should contain process ID in brackets
		if !strings.Contains(logMessage, "[") || !strings.Contains(logMessage, "]") {
			t.Errorf("Expected process ID in cron log: %s", logMessage)
		}
	}
}

func TestGenerateAuthLog(t *testing.T) {
	generator := NewLogGenerator("auth-host")

	for i := 0; i < 20; i++ {
		logMessage := generator.generateAuthLog()

		if !strings.HasPrefix(logMessage, "<86> auth-host") {
			t.Errorf("Expected auth log format, got: %s", logMessage)
		}

		// Should contain sshd or sudo
		hasAuthType := strings.Contains(logMessage, "sshd") || strings.Contains(logMessage, "sudo")
		if !hasAuthType {
			t.Errorf("Expected sshd or sudo in auth log: %s", logMessage)
		}
	}
}

func TestGenerateLoginAudit_Success(t *testing.T) {
	generator := NewLogGenerator("login-host")

	successCount := 0
	failureCount := 0

	// Generate many logs to test both success and failure cases
	for i := 0; i < 100; i++ {
		logMessage := generator.GenerateLoginAudit()

		if !strings.HasPrefix(logMessage, "<86> login-host") {
			t.Errorf("Expected login audit format, got: %s", logMessage)
		}

		if strings.Contains(logMessage, "Accepted") || strings.Contains(logMessage, "opened") || strings.Contains(logMessage, "New session") {
			successCount++
		} else if strings.Contains(logMessage, "Failed") || strings.Contains(logMessage, "FAILED") {
			failureCount++
		}
	}

	// Should have both successes and failures (80% success rate expected)
	if successCount == 0 {
		t.Error("Expected some successful login audits")
	}

	if failureCount == 0 {
		t.Error("Expected some failed login audits")
	}

	// Success rate should be roughly 80%
	successRate := float64(successCount) / 100.0
	if successRate < 0.6 || successRate > 0.95 {
		t.Logf("Warning: Success rate is %f, expected around 0.8", successRate)
	}
}

func TestGenerateLoginAudit_ContainsUsername(t *testing.T) {
	generator := NewLogGenerator("login-host")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateLoginAudit()

		// Should contain at least one username
		hasUsername := false
		for _, username := range generator.usernames {
			if strings.Contains(logMessage, username) {
				hasUsername = true
				break
			}
		}

		if !hasUsername {
			t.Errorf("Expected username in login audit: %s", logMessage)
		}
	}
}

func TestGenerateLoginAudit_ContainsDynamicElements(t *testing.T) {
	generator := NewLogGenerator("login-host")

	logMessage := generator.GenerateLoginAudit()

	// Should contain some dynamic elements
	// Check for process ID pattern [digits]
	if !strings.Contains(logMessage, "[") {
		t.Errorf("Expected process ID in login audit: %s", logMessage)
	}
}

func TestGenerateLogoutAudit(t *testing.T) {
	generator := NewLogGenerator("logout-host")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateLogoutAudit()

		if !strings.HasPrefix(logMessage, "<86> logout-host") {
			t.Errorf("Expected logout audit format, got: %s", logMessage)
		}

		// Should contain logout-related keywords
		hasLogoutKeyword := strings.Contains(logMessage, "disconnect") ||
			strings.Contains(logMessage, "logged out") ||
			strings.Contains(logMessage, "Removed session") ||
			strings.Contains(logMessage, "closed")

		if !hasLogoutKeyword {
			t.Errorf("Expected logout keyword in message: %s", logMessage)
		}
	}
}

func TestGenerateLogoutAudit_ContainsDynamicElements(t *testing.T) {
	generator := NewLogGenerator("logout-host")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateLogoutAudit()

		// Should contain process ID or session ID
		if !strings.Contains(logMessage, "[") {
			t.Errorf("Expected process/session ID in logout audit: %s", logMessage)
		}
	}
}

func TestGenerateRandomHash(t *testing.T) {
	generator := NewLogGenerator("test-host")

	hash1 := generator.generateRandomHash()
	hash2 := generator.generateRandomHash()

	if len(hash1) != 43 {
		t.Errorf("Expected hash length 43, got %d", len(hash1))
	}

	if len(hash2) != 43 {
		t.Errorf("Expected hash length 43, got %d", len(hash2))
	}

	// Hashes should be different (very high probability)
	if hash1 == hash2 {
		t.Error("Expected different random hashes")
	}

	// Hash should only contain alphanumeric characters
	for _, char := range hash1 {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9')) {
			t.Errorf("Hash contains invalid character: %c", char)
		}
	}
}

func TestLogGenerator_Usernames(t *testing.T) {
	generator := NewLogGenerator("test-host")

	expectedUsernames := []string{"motadata", "admin", "developer", "operator", "sysadmin"}

	if len(generator.usernames) != len(expectedUsernames) {
		t.Errorf("Expected %d usernames, got %d", len(expectedUsernames), len(generator.usernames))
	}

	for _, expected := range expectedUsernames {
		found := false
		for _, actual := range generator.usernames {
			if actual == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected username '%s' not found in generator", expected)
		}
	}
}

func TestLogGenerator_AllMethodsProduceValidLogs(t *testing.T) {
	generator := NewLogGenerator("comprehensive-test")

	testCases := []struct {
		name     string
		generate func() string
	}{
		{"GenerateSyslog", generator.GenerateSyslog},
		{"GenerateLoginAudit", generator.GenerateLoginAudit},
		{"GenerateLogoutAudit", generator.GenerateLogoutAudit},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for i := 0; i < 10; i++ {
				logMessage := testCase.generate()

				if logMessage == "" {
					t.Errorf("%s returned empty string", testCase.name)
				}

				if !strings.HasPrefix(logMessage, "<86> comprehensive-test") {
					t.Errorf("%s: Expected log to start with '<86> comprehensive-test', got: %s", testCase.name, logMessage)
				}

				// Should not contain placeholder patterns like %s, %d
				if strings.Contains(logMessage, "%s") || strings.Contains(logMessage, "%d") || strings.Contains(logMessage, "%x") || strings.Contains(logMessage, "%X") {
					t.Errorf("%s: Log contains unformatted placeholder: %s", testCase.name, logMessage)
				}
			}
		})
	}
}

func TestLogGenerator_Randomness(t *testing.T) {
	generator := NewLogGenerator("random-test")

	// Generate multiple logs and ensure they're not all identical
	logs := make(map[string]bool)

	for i := 0; i < 50; i++ {
		logMessage := generator.GenerateSyslog()
		logs[logMessage] = true
	}

	// Should have generated multiple unique logs
	if len(logs) < 10 {
		t.Errorf("Expected at least 10 unique logs, got %d", len(logs))
	}
}

func TestLogGenerator_HostnameInAllLogs(t *testing.T) {
	hostname := "unique-hostname-12345"
	generator := NewLogGenerator(hostname)

	testFunctions := []func() string{
		generator.GenerateSyslog,
		generator.GenerateLoginAudit,
		generator.GenerateLogoutAudit,
	}

	for _, generateFunc := range testFunctions {
		for i := 0; i < 5; i++ {
			logMessage := generateFunc()
			if !strings.Contains(logMessage, hostname) {
				t.Errorf("Expected hostname '%s' in log: %s", hostname, logMessage)
			}
		}
	}
}

