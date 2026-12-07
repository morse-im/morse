package main

// handleCommands dispatches account commands before the server flags are parsed.
func handleCommands(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "login":
		return handleLogin(args)
	case "chats":
		return handleChats(args)
	case "accounts":
		return handleAccounts(args)
	case "speech":
		return handleSpeech(args)
	case "send":
		return handleSend(args)
	case "history":
		return handleHistory(args)
	default:
		return false
	}
}
