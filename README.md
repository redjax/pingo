# Pingo

A wrapper for `ping` in Go.

## Usage

`pingo[.exe] --help` to see usage.

`pingo[.exe] start -t <target> [-s <sleep>] [-r <repeat>] [--debug] [--log-file <filename.log>]`

If `-r` is not declared, or is `-r 0`, pinging will repeat indefinitely.

## Example

Ping Google 12 times, pausing 4 times between each ping, and log to `./google.com.log`:

`pingo[.exe] start -t www.google.com -s 4 -r 12 --log-file google.com.log`
