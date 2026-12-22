package main

import "slices"

const help = `Goodput, a self-hosted speed test

Usage:
  goodput                 Run the server
  goodput test ADDRESS    Test the speed to a server from this machine
  goodput hash-password   Make the hash for GOODPUT_PASSWORD_HASH
  goodput healthcheck     Check that the server on this machine answers
  goodput version         Print the version

Run "goodput test --help" for its options.

Environment variables of the server:
  GOODPUT_ADDRESS             Address and port to listen on. Default: :8080
  GOODPUT_DATABASE            SQLite file. Default: /data/goodput.db
  GOODPUT_LOG_LEVEL           debug, info, warn or error. Default: info
  GOODPUT_MAX_STREAMS         Connections for all tests together, five for each
                              test. Default: 50

  GOODPUT_USERNAME            Name to sign in with. Default: admin
  GOODPUT_PASSWORD_HASH       Hash of the password, from hash-password. Without
                              it nobody can sign in with a password.
  GOODPUT_PASSWORD_HASH_FILE  File with the hash, instead of the hash itself
  GOODPUT_AUTH_HEADER         Header with the user a trusted proxy has signed
                              in, such as Remote-User
  GOODPUT_TRUSTED_PROXIES     Addresses and networks of your reverse proxies,
                              separated by commas
  GOODPUT_TOKEN               Lets "goodput test" name its results. At least 20
                              characters, the same on both sides.
  GOODPUT_PUBLIC_RESULTS      With true, everyone sees and may delete every
                              result. Default: false

  GOODPUT_CHART_DAYS          Days to keep charts, 0 for as long as their
                              results. Default: 30
  GOODPUT_RESULT_DAYS         Days to keep results, 0 for ever. Default: 0

More at https://github.com/maciejparol/goodput
`

const testHelp = `Test the speed to a Goodput server from this machine

Usage: goodput test [options] ADDRESS

Options:
  --name NAME   Name the result, such as NAS. Needs GOODPUT_TOKEN.
  --json        Print JSON, in bits per second and milliseconds

Environment variables:
  GOODPUT_TOKEN   The same as on the server. Only needed for --name.

Examples:
  goodput test https://speed.example.com
  GOODPUT_TOKEN=... goodput test --name NAS https://speed.example.com
`

func asksForHelp(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		return arg == "help" || arg == "-h" || arg == "-help" || arg == "--help"
	})
}
