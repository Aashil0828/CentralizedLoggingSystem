package linux

import (
	"LogServer/internal/common"
	"fmt"
	"math/rand"
	"time"
)

// LogGenerator generates Linux system logs
type LogGenerator struct {
	hostname  string
	usernames []string
	random    *rand.Rand
}

// NewLogGenerator creates a new Linux log generator
func NewLogGenerator(hostname string) *LogGenerator {
	return &LogGenerator{
		hostname: hostname,
		usernames: []string{
			"motadata",
			"admin",
			"developer",
			"operator",
			"sysadmin",
		},
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GenerateSyslog generates a syslog message (kernel, cron, or auth)
func (generator *LogGenerator) GenerateSyslog() *common.LogMessage {
	syslogTypes := []func() *common.LogMessage{
		generator.generateKernelLog,
		generator.generateCronLog,
		generator.generateAuthLog,
	}

	selectedType := syslogTypes[generator.random.Intn(len(syslogTypes))]
	return selectedType()
}

// generateKernelLog generates a kernel-related syslog message
func (generator *LogGenerator) generateKernelLog() *common.LogMessage {
	kernelMessages := []string{
		"kernel: [%d.%d] CPU%d: Core temperature above threshold, cpu clock throttled",
		"kernel: [%d.%d] eth0: link up, 1000Mbps, full-duplex, lpa 0x%X",
		"kernel: [%d.%d] EXT4-fs (sda1): mounted filesystem with ordered data mode",
		"kernel: [%d.%d] usb 1-1: new high-speed USB device number %d using xhci_hcd",
		"kernel: [%d.%d] oom-killer: Out of memory: Killed process %d",
	}

	message := kernelMessages[generator.random.Intn(len(kernelMessages))]
	timestamp1 := generator.random.Intn(10000)
	timestamp2 := generator.random.Intn(1000000)

	var formattedMessage string
	switch generator.random.Intn(5) {
	case 0:
		formattedMessage = fmt.Sprintf(message, timestamp1, timestamp2, generator.random.Intn(8))
	case 1:
		formattedMessage = fmt.Sprintf(message, timestamp1, timestamp2, generator.random.Intn(0xFFFF))
	case 2:
		formattedMessage = fmt.Sprintf(message, timestamp1, timestamp2)
	case 3:
		formattedMessage = fmt.Sprintf(message, timestamp1, timestamp2, generator.random.Intn(10)+1)
	default:
		formattedMessage = fmt.Sprintf(message, timestamp1, timestamp2, generator.random.Intn(30000)+1000)
	}

	return common.NewLogMessage(
		time.Now(),
		"system.kernel",
		"kernel",
		"",
		generator.hostname,
		"INFO",
		"",
		formattedMessage,
	)
}

// generateCronLog generates a cron-related syslog message
func (generator *LogGenerator) generateCronLog() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]
	cronMessages := []string{
		"CRON[%d]: (root) CMD (/usr/bin/backup.sh)",
		"CRON[%d]: (%s) CMD (/usr/local/bin/cleanup.sh)",
		"CRON[%d]: (root) CMD (/usr/sbin/logrotate /etc/logrotate.conf)",
		"CRON[%d]: (%s) CMD (cd /home/%s && /usr/bin/python3 script.py)",
		"cron[%d]: (%s) RELOAD (crontab)",
	}

	message := cronMessages[generator.random.Intn(len(cronMessages))]
	processID := generator.random.Intn(30000) + 1000

	var formattedMessage string
	if generator.random.Intn(2) == 0 {
		formattedMessage = fmt.Sprintf(message, processID)
	} else {
		formattedMessage = fmt.Sprintf(message, processID, username, username)
	}

	return common.NewLogMessage(
		time.Now(),
		"system.cron",
		"cron",
		username,
		generator.hostname,
		"INFO",
		"",
		formattedMessage,
	)
}

// generateAuthLog generates an authentication-related syslog message
func (generator *LogGenerator) generateAuthLog() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]
	processID := generator.random.Intn(30000) + 1000
	ipOctet := generator.random.Intn(254) + 1
	port := generator.random.Intn(60000) + 1024
	userID := generator.random.Intn(2000) + 1000

	sourceIP := fmt.Sprintf("192.168.1.%d", ipOctet)

	authMessages := []struct {
		message  string
		severity string
	}{
		{fmt.Sprintf("sshd[%d]: Accepted publickey for %s from %s port %d ssh2", processID, username, sourceIP, port), "INFO"},
		{fmt.Sprintf("sshd[%d]: Failed password for %s from 10.0.0.%d port %d ssh2", processID, username, ipOctet, port), "WARNING"},
		{fmt.Sprintf("sudo: pam_unix(sudo:session): session opened for user root(uid=0) by %s(uid=%d)", username, userID), "INFO"},
		{"sudo: pam_unix(sudo:session): session closed for user root", "INFO"},
		{fmt.Sprintf("sshd[%d]: Connection closed by 172.16.0.%d port %d [preauth]", processID, ipOctet, port), "WARNING"},
	}

	selected := authMessages[generator.random.Intn(len(authMessages))]

	return common.NewLogMessage(
		time.Now(),
		"authentication",
		"sshd",
		username,
		generator.hostname,
		selected.severity,
		sourceIP,
		selected.message,
	)
}

// GenerateLoginAudit generates a login audit log
func (generator *LogGenerator) GenerateLoginAudit() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]
	isSuccess := generator.random.Intn(10) < 8 // 80% success rate
	ipOctet := generator.random.Intn(254) + 1
	sourceIP := fmt.Sprintf("192.168.1.%d", ipOctet)

	if isSuccess {
		loginMessages := []string{
			"sshd[%d]: Accepted password for %s from %s port %d ssh2",
			"login[%d]: pam_unix(login:session): session opened for user %s by LOGIN(uid=0)",
			"systemd-logind[%d]: New session %d of user %s",
			"sshd[%d]: Accepted publickey for %s from %s port %d ssh2: RSA SHA256:%s",
		}
		message := loginMessages[generator.random.Intn(len(loginMessages))]
		processID := generator.random.Intn(30000) + 1000
		port := generator.random.Intn(60000) + 1024
		sessionID := generator.random.Intn(1000) + 1
		hash := generator.generateRandomHash()

		var formattedMessage string
		switch generator.random.Intn(4) {
		case 0, 3:
			formattedMessage = fmt.Sprintf(message, processID, username, sourceIP, port, hash)
		case 1:
			formattedMessage = fmt.Sprintf(message, processID, username)
		default:
			formattedMessage = fmt.Sprintf(message, processID, sessionID, username)
		}

		return common.NewLogMessage(
			time.Now(),
			"login.audit",
			"sshd",
			username,
			generator.hostname,
			"INFO",
			sourceIP,
			fmt.Sprintf("User logged in successfully - %s", formattedMessage),
		)
	}

	// Failed login
	failureMessages := []string{
		"sshd[%d]: Failed password for %s from %s port %d ssh2",
		"sshd[%d]: Failed password for invalid user %s from %s port %d ssh2",
		"login[%d]: FAILED LOGIN (%d) on '/dev/tty1' FOR '%s', Authentication failure",
		"sshd[%d]: Connection closed by authenticating user %s %s port %d [preauth]",
	}

	message := failureMessages[generator.random.Intn(len(failureMessages))]
	processID := generator.random.Intn(30000) + 1000
	port := generator.random.Intn(60000) + 1024
	attempts := generator.random.Intn(5) + 1

	var formattedMessage string
	switch generator.random.Intn(4) {
	case 0, 1, 3:
		formattedMessage = fmt.Sprintf(message, processID, username, sourceIP, port)
	default:
		formattedMessage = fmt.Sprintf(message, processID, attempts, username)
	}

	return common.NewLogMessage(
		time.Now(),
		"login.audit",
		"sshd",
		username,
		generator.hostname,
		"WARNING",
		sourceIP,
		fmt.Sprintf("User login failed - %s", formattedMessage),
	)
}

// GenerateLogoutAudit generates a logout audit log
func (generator *LogGenerator) GenerateLogoutAudit() *common.LogMessage {
	username := generator.usernames[generator.random.Intn(len(generator.usernames))]
	ipOctet := generator.random.Intn(254) + 1
	sourceIP := fmt.Sprintf("192.168.1.%d", ipOctet)

	logoutMessages := []string{
		"sshd[%d]: Received disconnect from %s port %d:11: disconnected by user",
		"systemd-logind[%d]: Session %d logged out. Waiting for processes to exit",
		"systemd-logind[%d]: Removed session %d",
		"sshd[%d]: pam_unix(sshd:session): session closed for user %s",
		"login[%d]: pam_unix(login:session): session closed for user %s",
	}

	message := logoutMessages[generator.random.Intn(len(logoutMessages))]
	processID := generator.random.Intn(30000) + 1000
	port := generator.random.Intn(60000) + 1024
	sessionID := generator.random.Intn(1000) + 1

	var formattedMessage string
	switch generator.random.Intn(5) {
	case 0:
		formattedMessage = fmt.Sprintf(message, processID, sourceIP, port)
	case 1, 2:
		formattedMessage = fmt.Sprintf(message, processID, sessionID)
	default:
		formattedMessage = fmt.Sprintf(message, processID, username)
	}

	return common.NewLogMessage(
		time.Now(),
		"logout.audit",
		"sshd",
		username,
		generator.hostname,
		"INFO",
		sourceIP,
		fmt.Sprintf("User logged out - %s", formattedMessage),
	)
}

// generateRandomHash generates a random hash string
func (generator *LogGenerator) generateRandomHash() string {
	const characters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	hash := make([]byte, 43)
	for i := range hash {
		hash[i] = characters[generator.random.Intn(len(characters))]
	}
	return string(hash)
}

