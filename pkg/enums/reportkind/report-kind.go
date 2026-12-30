// Package reportkind enumerates what a user can report.
package reportkind

const (
	// AIMessage is a Lily AI chat reply; the target is the message id.
	AIMessage = "ai_message"
	// AssistantCommand is a voice assistant reply; the target is the command id.
	AssistantCommand = "assistant_command"
	// DirectMessage is a message from a friend; the target is the message id.
	DirectMessage = "direct_message"
	// User is a person the reporter is, or asked to be, connected to; the target is the user id.
	User = "user"
)

func Values() []string { return []string{AIMessage, AssistantCommand, DirectMessage, User} }
