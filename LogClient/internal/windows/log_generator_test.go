package windows

import (
	"strings"
	"testing"
)

func TestNewLogGenerator(t *testing.T) {
	hostname := "WIN-TEST-HOST"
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

func TestGenerateLoginAudit(t *testing.T) {
	generator := NewLogGenerator("WIN-LOGIN-TEST")

	successCount := 0
	failureCount := 0

	// Generate many logs to test both success and failure cases
	for i := 0; i < 100; i++ {
		logMessage := generator.GenerateLoginAudit()

		if !strings.HasPrefix(logMessage, "<134> WIN-LOGIN-TEST") {
			t.Errorf("Expected login audit format, got: %s", logMessage)
		}

		if !strings.Contains(logMessage, "Microsoft-Windows-Security-Auditing") {
			t.Errorf("Expected Microsoft-Windows-Security-Auditing in log: %s", logMessage)
		}

		if strings.Contains(logMessage, "successfully logged on") || strings.Contains(logMessage, "Special privileges") {
			successCount++
		} else if strings.Contains(logMessage, "failed to log on") || strings.Contains(logMessage, "Logon failure") {
			failureCount++
		}
	}

	// Should have both successes and failures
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
	generator := NewLogGenerator("WIN-USER-TEST")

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

func TestGenerateLogoutAudit(t *testing.T) {
	generator := NewLogGenerator("WIN-LOGOUT-TEST")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateLogoutAudit()

		if !strings.HasPrefix(logMessage, "<134> WIN-LOGOUT-TEST") {
			t.Errorf("Expected logout audit format, got: %s", logMessage)
		}

		if !strings.Contains(logMessage, "Microsoft-Windows-Security-Auditing") {
			t.Errorf("Expected Microsoft-Windows-Security-Auditing in log: %s", logMessage)
		}

		// Should contain logout-related keywords
		hasLogoutKeyword := strings.Contains(logMessage, "logged off") ||
			strings.Contains(logMessage, "disconnected") ||
			strings.Contains(logMessage, "logoff")

		if !hasLogoutKeyword {
			t.Errorf("Expected logout keyword in message: %s", logMessage)
		}
	}
}

func TestGenerateEventLog(t *testing.T) {
	generator := NewLogGenerator("WIN-EVENT-TEST")

	applicationCount := 0
	systemCount := 0

	for i := 0; i < 50; i++ {
		logMessage := generator.GenerateEventLog()

		if !strings.HasPrefix(logMessage, "<134> WIN-EVENT-TEST") {
			t.Errorf("Expected event log format, got: %s", logMessage)
		}

		if strings.Contains(logMessage, "Application") {
			applicationCount++
		} else if strings.Contains(logMessage, "System") {
			systemCount++
		}
	}

	// Should have both application and system events
	if applicationCount == 0 {
		t.Error("Expected some application events")
	}

	if systemCount == 0 {
		t.Error("Expected some system events")
	}
}

func TestGenerateApplicationEvent(t *testing.T) {
	generator := NewLogGenerator("WIN-APP-TEST")

	for i := 0; i < 20; i++ {
		logMessage := generator.generateApplicationEvent()

		if !strings.HasPrefix(logMessage, "<134> WIN-APP-TEST Application") {
			t.Errorf("Expected application event format, got: %s", logMessage)
		}

		// Should contain application-related content
		hasAppContent := strings.Contains(logMessage, ".exe") ||
			strings.Contains(logMessage, "Event ID") ||
			strings.Contains(logMessage, "service")

		if !hasAppContent {
			t.Errorf("Expected application content in log: %s", logMessage)
		}
	}
}

func TestGenerateSystemEvent(t *testing.T) {
	generator := NewLogGenerator("WIN-SYS-TEST")

	for i := 0; i < 20; i++ {
		logMessage := generator.generateSystemEvent()

		if !strings.HasPrefix(logMessage, "<134> WIN-SYS-TEST System") {
			t.Errorf("Expected system event format, got: %s", logMessage)
		}

		// Should contain system-related keywords
		hasSystemKeyword := strings.Contains(logMessage, "uptime") ||
			strings.Contains(logMessage, "service") ||
			strings.Contains(logMessage, "reboot") ||
			strings.Contains(logMessage, "shutdown") ||
			strings.Contains(logMessage, "driver") ||
			strings.Contains(logMessage, "time") ||
			strings.Contains(logMessage, "Update")

		if !hasSystemKeyword {
			t.Errorf("Expected system keyword in log: %s", logMessage)
		}
	}
}

func TestGenerateFileAudit(t *testing.T) {
	generator := NewLogGenerator("WIN-FILE-TEST")

	readCount := 0
	writeCount := 0
	deleteCount := 0

	for i := 0; i < 60; i++ {
		logMessage := generator.GenerateFileAudit()

		if !strings.HasPrefix(logMessage, "<134> WIN-FILE-TEST") {
			t.Errorf("Expected file audit format, got: %s", logMessage)
		}

		if !strings.Contains(logMessage, "Microsoft-Windows-Security-Auditing") {
			t.Errorf("Expected Microsoft-Windows-Security-Auditing in log: %s", logMessage)
		}

		// Should contain file path
		if !strings.Contains(logMessage, ":\\") {
			t.Errorf("Expected Windows file path in log: %s", logMessage)
		}

		// Count operation types
		if strings.Contains(logMessage, "read") {
			readCount++
		} else if strings.Contains(logMessage, "write") {
			writeCount++
		} else if strings.Contains(logMessage, "delete") {
			deleteCount++
		}
	}

	// Should have all three operation types
	if readCount == 0 {
		t.Error("Expected some read operations")
	}

	if writeCount == 0 {
		t.Error("Expected some write operations")
	}

	if deleteCount == 0 {
		t.Error("Expected some delete operations")
	}
}

func TestGenerateFileAudit_ContainsUsername(t *testing.T) {
	generator := NewLogGenerator("WIN-FILE-USER-TEST")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateFileAudit()

		// Should contain at least one username
		hasUsername := false
		for _, username := range generator.usernames {
			if strings.Contains(logMessage, username) {
				hasUsername = true
				break
			}
		}

		if !hasUsername {
			t.Errorf("Expected username in file audit: %s", logMessage)
		}
	}
}

func TestGenerateUserAudit(t *testing.T) {
	generator := NewLogGenerator("WIN-USER-AUDIT-TEST")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateUserAudit()

		if !strings.HasPrefix(logMessage, "<134> WIN-USER-AUDIT-TEST") {
			t.Errorf("Expected user audit format, got: %s", logMessage)
		}

		if !strings.Contains(logMessage, "Microsoft-Windows-Security-Auditing") {
			t.Errorf("Expected Microsoft-Windows-Security-Auditing in log: %s", logMessage)
		}

		// Should contain user management keywords
		hasUserKeyword := strings.Contains(logMessage, "account") ||
			strings.Contains(logMessage, "user") ||
			strings.Contains(logMessage, "member") ||
			strings.Contains(logMessage, "group") ||
			strings.Contains(logMessage, "Privilege")

		if !hasUserKeyword {
			t.Errorf("Expected user management keyword in log: %s", logMessage)
		}
	}
}

func TestLogGenerator_Usernames(t *testing.T) {
	generator := NewLogGenerator("WIN-USERNAME-TEST")

	expectedUsernames := []string{"Motadata", "Administrator", "Developer", "ServiceAccount", "BackupUser"}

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
	generator := NewLogGenerator("WIN-COMPREHENSIVE-TEST")

	testCases := []struct {
		name     string
		generate func() string
	}{
		{"GenerateLoginAudit", generator.GenerateLoginAudit},
		{"GenerateLogoutAudit", generator.GenerateLogoutAudit},
		{"GenerateEventLog", generator.GenerateEventLog},
		{"GenerateFileAudit", generator.GenerateFileAudit},
		{"GenerateUserAudit", generator.GenerateUserAudit},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for i := 0; i < 10; i++ {
				logMessage := testCase.generate()

				if logMessage == "" {
					t.Errorf("%s returned empty string", testCase.name)
				}

				if !strings.HasPrefix(logMessage, "<134> WIN-COMPREHENSIVE-TEST") {
					t.Errorf("%s: Expected log to start with '<134> WIN-COMPREHENSIVE-TEST', got: %s", testCase.name, logMessage)
				}

				// Should not contain placeholder patterns
				if strings.Contains(logMessage, "%s") || strings.Contains(logMessage, "%d") || strings.Contains(logMessage, "%x") || strings.Contains(logMessage, "%X") {
					t.Errorf("%s: Log contains unformatted placeholder: %s", testCase.name, logMessage)
				}
			}
		})
	}
}

func TestLogGenerator_Randomness(t *testing.T) {
	generator := NewLogGenerator("WIN-RANDOM-TEST")

	// Generate multiple logs and ensure they're not all identical
	logs := make(map[string]bool)

	for i := 0; i < 50; i++ {
		logMessage := generator.GenerateEventLog()
		logs[logMessage] = true
	}

	// Should have generated multiple unique logs
	if len(logs) < 10 {
		t.Errorf("Expected at least 10 unique logs, got %d", len(logs))
	}
}

func TestLogGenerator_HostnameInAllLogs(t *testing.T) {
	hostname := "WIN-UNIQUE-HOSTNAME-67890"
	generator := NewLogGenerator(hostname)

	testFunctions := []func() string{
		generator.GenerateLoginAudit,
		generator.GenerateLogoutAudit,
		generator.GenerateEventLog,
		generator.GenerateFileAudit,
		generator.GenerateUserAudit,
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

func TestGenerateFileAudit_ValidFilePaths(t *testing.T) {
	generator := NewLogGenerator("WIN-PATH-TEST")

	for i := 0; i < 20; i++ {
		logMessage := generator.GenerateFileAudit()

		// Should contain valid Windows path patterns
		hasValidPath := strings.Contains(logMessage, "C:\\") ||
			strings.Contains(logMessage, "D:\\")

		if !hasValidPath {
			t.Errorf("Expected valid Windows path in log: %s", logMessage)
		}
	}
}

func TestGenerateSystemEvent_ContainsTimestamp(t *testing.T) {
	generator := NewLogGenerator("WIN-TIME-TEST")

	foundTimestamp := false

	for i := 0; i < 30; i++ {
		logMessage := generator.generateSystemEvent()

		// Check if any log contains a timestamp (format: YYYY-MM-DD HH:MM:SS)
		if strings.Contains(logMessage, "time has changed to") {
			foundTimestamp = true
			// Verify timestamp format
			if !strings.Contains(logMessage, "-") || !strings.Contains(logMessage, ":") {
				t.Errorf("Expected valid timestamp format in log: %s", logMessage)
			}
		}
	}

	if !foundTimestamp {
		t.Log("Note: No timestamp log generated in 30 attempts (this is random, may be okay)")
	}
}

