package windows

import (
	"LogServer/internal/common"
	"fmt"
	"math/rand"
	"time"
)

// LogGenerator generates Windows system logs
type LogGenerator struct {
	hostname  string
	usernames []string
	random    *rand.Rand
}

// NewLogGenerator creates a new Windows log generator
func NewLogGenerator(hostname string) *LogGenerator {
	return &LogGenerator{
		hostname: hostname,
		usernames: []string{
			"Motadata",
			"Administrator",
			"Developer",
			"ServiceAccount",
			"BackupUser",
		},
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GenerateLoginAudit generates a Windows login audit log
func (generator *LogGenerator) GenerateLoginAudit() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]
	isSuccess := generator.random.Intn(10) < 8 // 80% success rate
	ipOctet := generator.random.Intn(254) + 1
	sourceIP := fmt.Sprintf("10.0.0.%d", ipOctet)

	if isSuccess {
		successMessages := []string{
			"A user account was successfully logged on. Account Name: %s",
			"An account was successfully logged on. Subject: Account Name: %s, Logon Type: %d",
			"Special privileges assigned to new logon. Account Name: %s",
			"A logon was attempted using explicit credentials. Account Name: %s, Target Server Name: %s",
		}

		message := successMessages[generator.random.Intn(len(successMessages))]
		logonType := generator.random.Intn(11) + 2 // Logon types 2-12
		targetServer := fmt.Sprintf("SERVER-%d", generator.random.Intn(100))

		var formattedMessage string
		switch generator.random.Intn(4) {
		case 0:
			formattedMessage = fmt.Sprintf(message, username)
		case 1:
			formattedMessage = fmt.Sprintf(message, username, logonType)
		case 2:
			formattedMessage = fmt.Sprintf(message, username)
		default:
			formattedMessage = fmt.Sprintf(message, username, targetServer)
		}

		return common.NewLogMessage(
			time.Now(),
			"login.audit",
			"Microsoft-Windows-Security-Auditing",
			username,
			generator.hostname,
			"INFO",
			sourceIP,
			fmt.Sprintf("User logged in successfully - %s", formattedMessage),
		)
	}

	// Failed login
	failureMessages := []string{
		"An account failed to log on. Account Name: %s, Failure Reason: Unknown user name or bad password",
		"An account failed to log on. Account Name: %s, Status: 0x%X",
		"Logon failure. Account Name: %s, Failure Information: Account locked out",
		"A logon was attempted using explicit credentials. Account Name: %s, Result: Failed",
	}

	message := failureMessages[generator.random.Intn(len(failureMessages))]
	statusCode := generator.random.Intn(0xFFFF)

	var formattedMessage string
	if generator.random.Intn(2) == 0 {
		formattedMessage = fmt.Sprintf(message, username)
	} else {
		formattedMessage = fmt.Sprintf(message, username, statusCode)
	}

	return common.NewLogMessage(
		time.Now(),
		"login.audit",
		"Microsoft-Windows-Security-Auditing",
		username,
		generator.hostname,
		"WARNING",
		sourceIP,
		fmt.Sprintf("User login failed - %s", formattedMessage),
	)
}

// GenerateLogoutAudit generates a Windows logout audit log
func (generator *LogGenerator) GenerateLogoutAudit() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]

	logoutMessages := []string{
		"A user account was logged off. Account Name: %s",
		"An account was logged off. Subject: Account Name: %s, Logon ID: 0x%X",
		"A session was disconnected from a Window Station. Account Name: %s",
		"User initiated logoff. Account Name: %s, Session ID: %d",
	}

	message := logoutMessages[generator.random.Intn(len(logoutMessages))]
	logonID := generator.random.Intn(0xFFFFFF)
	sessionID := generator.random.Intn(100) + 1

	var formattedMessage string
	switch generator.random.Intn(4) {
	case 0, 2:
		formattedMessage = fmt.Sprintf(message, username)
	case 1:
		formattedMessage = fmt.Sprintf(message, username, logonID)
	default:
		formattedMessage = fmt.Sprintf(message, username, sessionID)
	}

	return common.NewLogMessage(
		time.Now(),
		"logout.audit",
		"Microsoft-Windows-Security-Auditing",
		username,
		generator.hostname,
		"INFO",
		"",
		fmt.Sprintf("User logged out - %s", formattedMessage),
	)
}

// GenerateEventLog generates a Windows application or system event log
func (generator *LogGenerator) GenerateEventLog() *common.LogMessage {
	eventTypes := []func() *common.LogMessage{
		generator.generateApplicationEvent,
		generator.generateSystemEvent,
	}

	selectedType := eventTypes[generator.random.Intn(len(eventTypes))]
	return selectedType()
}

// generateApplicationEvent generates an application event log
func (generator *LogGenerator) generateApplicationEvent() *common.LogMessage {
	applications := []string{
		"explorer.exe",
		"chrome.exe",
		"outlook.exe",
		"sqlservr.exe",
		"w3wp.exe",
		"iexplore.exe",
	}

	application := applications[generator.random.Intn(len(applications))]
	version := fmt.Sprintf("%d.%d.%d.%d",
		generator.random.Intn(10)+1,
		generator.random.Intn(100),
		generator.random.Intn(1000),
		generator.random.Intn(10000))
	timestamp := generator.random.Intn(0x7FFFFFFF)
	eventID := generator.random.Intn(10000) + 1000

	applicationEvents := []struct {
		message  string
		severity string
	}{
		{fmt.Sprintf("The application %s started successfully", application), "INFO"},
		{fmt.Sprintf("Faulting application name: %s, version: %s, time stamp: 0x%x", application, version, timestamp), "ERROR"},
		{fmt.Sprintf("%s has been installed successfully", application), "INFO"},
		{fmt.Sprintf("The description for Event ID %d from source %s cannot be found", eventID, application), "WARNING"},
		{fmt.Sprintf("%s service entered the running state", application), "INFO"},
		{fmt.Sprintf("The program %s stopped responding and was closed", application), "ERROR"},
	}

	selected := applicationEvents[generator.random.Intn(len(applicationEvents))]

	return common.NewLogMessage(
		time.Now(),
		"windows.application",
		"Application",
		"",
		generator.hostname,
		selected.severity,
		"",
		selected.message,
	)
}

// generateSystemEvent generates a system event log
func (generator *LogGenerator) generateSystemEvent() *common.LogMessage {
	services := []string{
		"Windows Update",
		"Windows Defender",
		"DHCP Client",
		"DNS Client",
		"Task Scheduler",
		"Print Spooler",
	}

	drivers := []string{
		"nvlddmkm.sys",
		"amdgpu.sys",
		"intelppm.sys",
		"disk.sys",
	}

	uptime := generator.random.Intn(1000000)
	service := services[generator.random.Intn(len(services))]
	errorCode := generator.random.Intn(0xFFFF)
	driver := drivers[generator.random.Intn(len(drivers))]
	currentTime := time.Now().Format("2006-01-02 15:04:05")

	systemEvents := []struct {
		message  string
		severity string
	}{
		{fmt.Sprintf("The system uptime is %d seconds", uptime), "INFO"},
		{fmt.Sprintf("The %s service entered the stopped state", service), "WARNING"},
		{fmt.Sprintf("The %s service entered the running state", service), "INFO"},
		{"The system has rebooted without cleanly shutting down first", "ERROR"},
		{fmt.Sprintf("The previous system shutdown was unexpected. Error code: 0x%X", errorCode), "ERROR"},
		{fmt.Sprintf("A driver has failed to load. Driver name: %s", driver), "ERROR"},
		{fmt.Sprintf("The system time has changed to %s", currentTime), "INFO"},
		{"The Windows Update service is starting", "INFO"},
	}

	selected := systemEvents[generator.random.Intn(len(systemEvents))]

	return common.NewLogMessage(
		time.Now(),
		"windows.system",
		"System",
		"",
		generator.hostname,
		selected.severity,
		"",
		selected.message,
	)
}

// GenerateFileAudit generates a Windows file audit log
func (generator *LogGenerator) GenerateFileAudit() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]

	fileOperations := []string{"read", "write", "delete"}
	operation := fileOperations[generator.random.Intn(len(fileOperations))]

	// Generate file paths with username already filled in
	filePaths := []string{
		fmt.Sprintf("C:\\Users\\%s\\Documents\\report.docx", username),
		"C:\\Program Files\\Application\\config.xml",
		"C:\\Windows\\System32\\drivers\\etc\\hosts",
		"D:\\Data\\database.mdf",
		fmt.Sprintf("C:\\Users\\%s\\Desktop\\presentation.pptx", username),
		"C:\\inetpub\\wwwroot\\web.config",
	}

	filePath := filePaths[generator.random.Intn(len(filePaths))]

	fileAuditMessages := []string{
		fmt.Sprintf("An attempt was made to access an object. Subject: Account Name: %s, Object: File Name: %s, Access: %s", username, filePath, operation),
		fmt.Sprintf("A handle to an object was requested. Account Name: %s, Object Name: %s, Access Request: %s", username, filePath, operation),
		fmt.Sprintf("Object Access. User: %s, File: %s, Operation: %s, Result: Success", username, filePath, operation),
	}

	message := fileAuditMessages[generator.random.Intn(len(fileAuditMessages))]

	return common.NewLogMessage(
		time.Now(),
		"file.audit",
		"Microsoft-Windows-Security-Auditing",
		username,
		generator.hostname,
		"INFO",
		"",
		message,
	)
}

// GenerateUserAudit generates a Windows user audit log
func (generator *LogGenerator) GenerateUserAudit() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]
	adminUser := generator.usernames[0] // First user is typically admin

	userAuditMessages := []string{
		fmt.Sprintf("A user account was created. New Account: %s, Created By: %s", username, adminUser),
		fmt.Sprintf("A user account was deleted. Account Name: %s, Deleted By: %s", username, adminUser),
		fmt.Sprintf("A user account was changed. Account Name: %s, Changed By: %s", username, adminUser),
		fmt.Sprintf("A member was added to a security-enabled group. Member: %s, Group: Administrators, Added By: %s", username, adminUser),
		fmt.Sprintf("A member was removed from a security-enabled group. Member: %s, Group: Users, Removed By: %s", username, adminUser),
		fmt.Sprintf("User Account Management. Target Account: %s, Privilege Change: SeBackupPrivilege enabled", username),
	}

	message := userAuditMessages[generator.random.Intn(len(userAuditMessages))]

	return common.NewLogMessage(
		time.Now(),
		"user.audit",
		"Microsoft-Windows-Security-Auditing",
		username,
		generator.hostname,
		"INFO",
		"",
		message,
	)
}

