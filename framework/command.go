package framework

type (
	Command func(Context)

	CommandStruct struct {
		command Command
		help    string
	}

	CmdMap map[string]CommandStruct

	CommandHandler struct {
		cmds CmdMap
	}
)

func NewCommandHandler() *CommandHandler {
	return &CommandHandler{make(CmdMap)}
}

func (handler *CommandHandler) GetCmds() CmdMap {
	return handler.cmds
}

func (handler *CommandHandler) Get(name string) (*Command, bool) {

	cmd, found := handler.cmds[name]

	return &cmd.command, found
}

func (handler *CommandHandler) Register(name string, cmd Command, helpMessage string) {
	tempCmdStruct := CommandStruct{command: cmd, help: helpMessage}
	handler.cmds[name] = tempCmdStruct
}

func (command CommandStruct) GetHelp() string {
	return command.help
}
