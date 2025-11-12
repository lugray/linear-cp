# linear-cp

A small daemon that checks the clipboard every second for new content, and if it has changed to something that looks like a linear issue URL, it replaces it with a markdown link to the issue with the issue id as the link text. This is useful for copying it into descriptions or comments relating to the issue.

## Installation
- Build the project with `go build linear-cp.go`, and put the binary somewhere stable.
- Set up a daemon to run the binary. For mac, the provided plist file can be copied to `~/Library/LaunchAgents/com.github.lugray.linear-cp.plist`, and the `/path/to` updated appropriately. It can then be loaded with `launchctl load -w ~/Library/LaunchAgents/com.github.lugray.linear-cp.plist`.
