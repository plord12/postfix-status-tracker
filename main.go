package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"time"

	"github.com/jessevdk/go-flags"
)

// journald json format
type Journal struct {
	Message   string `json:"MESSAGE"`
	Timestamp int64  `json:"_SOURCE_REALTIME_TIMESTAMP,string"`
}

// payload to send to webserver
type Entry struct {
	Queue_Id  string `json:"queue_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}
type Payload struct {
	Type    string  `json:"type"`
	Source  string  `json:"source"`
	Entries []Entry `json:"entries"`
}

// options
type Options struct {
	Url        string `short:"u" long:"url" description:"Webhook url" env:"URL" required:"true"`
	Key        string `short:"k" long:"key" description:"Webhook key" env:"KEY" required:"true"`
	Follow     bool   `short:"f" long:"follow" description:"Follow journald" env:"FOLLOW"`
	CursorFile string `short:"c" long:"cursorfile" description:"Path to file containing cursor" default:"/var/lib/postfix-status-tracker/cursor" env:"CURSOR_FILE" required:"true"`
	Unit       string `short:"n" long:"unit" description:"Journald unit" env:"UNIT" default:"postfix" required:"true"`
	Identifier string `short:"i" long:"identifier" description:"Journald identifier" default:"postfix/smtp" env:"IDENTIFIER" required:"true"`
	Type       string `short:"t" long:"type" description:"Webhook type" default:"simulation" env:"TYPE" required:"true"`
	Source     string `short:"s" long:"source" description:"Webhook source" default:"smtp.example.net" env:"SOURCE" required:"true"`
	Verbose    bool   `short:"v" long:"verbose" description:"Extra outout" env:"VERBOSE"`
}

var options Options
var parser = flags.NewParser(&options, flags.Default)

func main() {
	// parse flags
	//
	_, err := parser.Parse()
	if err != nil {
		os.Exit(0)
	}

	// postfix status regex
	//
	re := regexp.MustCompile(`^([0-9A-F]+):.+dsn=(\S+), status=(\S+) \(([^\)]+)\)`)

	// journald command
	//
	journaldArgs := []string{"--cursor-file=" + options.CursorFile, "--output=json", "--unit=" + options.Unit, "--identifier=" + options.Identifier}
	if options.Follow {
		journaldArgs = append(journaldArgs, "--follow")
	}
	cmd := exec.Command("journalctl", journaldArgs...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		panic(fmt.Sprintf("Failed to create stdout pipe: %v", err))
	}
	if err := cmd.Start(); err != nil {
		panic(fmt.Sprintf("Failed to start command: %v", err))
	}

	client := &http.Client{}

	// Read the output in a loop
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		var journal Journal
		if err := json.Unmarshal([]byte(line), &journal); err != nil {
			log.Printf("Failed to unmarshal JSON: %v", err)
			continue
		}

		// Parse
		//
		// 94B0C4A5D7: to=<peter@plord.co.uk>, orig_to=<root>, relay=mail.plord.co.uk[82.39.94.236]:25, delay=1.7, delays=0.08/0.04/0.28/1.3, dsn=2.0.0, status=sent (250 2.0.0 Ok: queued as 18542729598)
		//
		// EDA154A509: to=<peter@plord.co.uk>, orig_to=<root>, relay=mail.plord.co.uk[82.39.94.236]:25, delay=8.3, delays=0.09/0.03/7.9/0.24, dsn=4.7.1, status=deferred (host mail.plord.co.uk[82.39.94.236] said: 451 4.7.1 Try again later (in reply to end of DATA command))
		//
		// 06C244561C: to=<plord1267@gmail.com>, relay=gmail-smtp-in.l.google.com[2a00:1450:4009:c0f::1b]:25, delay=0.77, delays=0.38/0.04/0.33/0.03, dsn=5.1.1, status=bounced (host gmail-smtp-in.l.google.com[2a00:1450:4009:c0f::1b] said: 550-5.1.1 The email account that you tried to reach does not exist. Please try 550-5.1.1 double-checking the recipient's email address for typos or 550-5.1.1 unnecessary spaces. For more information, go to 550 5.1.1  https://support.google.com/mail/?p=NoSuchUser ffacd0b85a97d-4eee294ef00si4092852f8f.454 - gsmtp (in reply to RCPT TO command))
		//
		matches := re.FindStringSubmatch(journal.Message)
		if len(matches) != 5 {
			continue
		}
		messageID := matches[1]
		dsn := matches[2]
		status := matches[3]
		message := matches[4]

		if options.Verbose {
			fmt.Printf("Timestamp: %d\n", journal.Timestamp)
			fmt.Printf("MessageId: %s\n", messageID)
			fmt.Printf("dsn: %s\n", dsn)
			fmt.Printf("status: %s\n", status)
			fmt.Printf("message: %s\n", message)
		}

		// create json payload
		//
		entry := Entry{Queue_Id: messageID, Status: status, Message: message, Timestamp: time.UnixMicro(journal.Timestamp).Local().Format("2006-01-02T15:04:05-07:00")}
		payload := Payload{Type: options.Type, Source: options.Source, Entries: []Entry{entry}}
		jsonPayload, err := json.Marshal(payload)
		if err != nil {
			panic(fmt.Sprintf("Error marshalling JSON: %v", err))
		}
		if options.Verbose {
			fmt.Printf("Payload: %s\n", string(jsonPayload[:]))
			fmt.Println("---------------------------")
		}
		req, err := http.NewRequest("POST", options.Url, bytes.NewBuffer(jsonPayload))
		if err != nil {
			panic(fmt.Sprintf("Error creating request: %v", err))
		}

		// set headers
		//
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", options.Key)

		// Send the request
		//
		resp, err := client.Do(req)
		if err != nil {
			panic(fmt.Sprintf("Error sending request: %v", err))
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			fmt.Println("Webhook status:", resp.Status)
		}
	}

	// Wait for the command to finish
	if err := cmd.Wait(); err != nil {
		panic(fmt.Sprintf("Command failed: %v", err))
	}
}
