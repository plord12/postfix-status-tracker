# postfix-status-tracker
Simple application that reads postfix delivery messages from journald and delivers them
to non profit manager via a webhook.

## Usage

```
# ./postfix-status-tracker --help
Usage:
  postfix-status-tracker [OPTIONS]

Application Options:
  -u, --url=        Webhook url [$URL]
  -k, --key=        Webhook key [$KEY]
  -f, --follow      Follow journald [$FOLLOW]
  -c, --cursorfile= Path to file containing cursor (default: /var/lib/postfix-status-tracker/cursor) [$CURSOR_FILE]
  -n, --unit=       Journald unit (default: postfix) [$UNIT]
  -i, --identifier= Journald identifier (default: postfix/smtp) [$IDENTIFIER]
  -t, --type=       Webhook type (default: simulation) [$TYPE]
  -s, --source=     Webhook source (default: smtp.example.net) [$SOURCE]
  -v, --verbose     Extra outout [$VERBOSE]

Help Options:
  -h, --help        Show this help message
```

## Installation

Add your url and key to postfix-status-tracker.service, then :

```
# make
# cp postfix-status-tracker /usr/local/bin
# cp postfix-status-tracker.service /usr/lib/systemd/system
# systemctl enable postfix-status-tracker
# systemctl start postfix-status-tracker
```
