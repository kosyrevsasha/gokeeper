// Command gokeeper is a CLI client for the GoKeeper service.
// It is the entry point of the application, handling subcommands and errors.
package main

import (
	"fmt"
	"os"

	"kosyrevsasha/gokeeper/client/commands"
	"kosyrevsasha/gokeeper/client/localcfg"
)

type cmdInfo struct {
	Name  string // "edit"
	Usage string // "<id> [--data ...] [--meta ...]"
	Desc  string
}

var commandsInfo = []cmdInfo{
	{"login", "--email <email> [--password ...]", "Аутентификация и сохранение токенов в config.json"},
	{"add-item", "[--data \"plaintext\"] [--meta \"name\"]", "Добавить запись (читает stdin, если --data не указан)"},
	{"list-items", "", "Показать список записей (с расшифровкой)"},
	{"get", "<id>", "Получить одну запись и расшифровать"},
	{"rm", "<id>", "Удалить запись"},
	{"edit", "<id> [--data ...] [--meta ...]", "Обновить данные и/или meta_data записи"},
	{"help", "", "Показать это сообщение"},
}

func usage(exitCode int, cmdName ...string) {
	fmt.Println("gokeeper client — CLI для работы с хранилищем паролей")
	fmt.Println("Usage:")
	for _, c := range commandsInfo {
		// если передан cmdName, печатаем только его
		if len(cmdName) > 0 && c.Name != cmdName[0] {
			continue
		}
		if c.Usage != "" {
			fmt.Printf("  gokeeper %-10s %-36s %s\n", c.Name, c.Usage, c.Desc)
		} else {
			fmt.Printf("  gokeeper %-10s %-36s %s\n", c.Name, "", c.Desc)
		}
	}
	os.Exit(exitCode)
}

func fail(cmd string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s error: %v\n", cmd, err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) < 2 {
		usage(2)
	}

	cfg, err := localcfg.Load()
	if err != nil {
		fail("config", err)
	}

	serverURL := cfg.ServerURL
	if env := os.Getenv("GOKEEPER_SERVER_URL"); env != "" {
		serverURL = env
	}
	if serverURL == "" {
		serverURL = "http://localhost:8080"
	}

	switch os.Args[1] {
	case "login":
		fail("login", commands.Login(serverURL))

	case "add-item":
		fail("add-item", commands.AddItem(serverURL))

	case "list-items":
		fail("list-items", commands.ListItems(serverURL))

	case "get":
		if len(os.Args) < 3 {
			usage(2, "get")
		}
		fail("get", commands.Get(serverURL, os.Args[2]))

	case "rm":
		if len(os.Args) < 3 {
			usage(2, "rm")
		}
		fail("rm", commands.Rm(serverURL, os.Args[2]))

	case "edit":
		if len(os.Args) < 3 {
			usage(2, "edit")
		}
		fail("edit", commands.Edit(serverURL, os.Args[2]))

	case "help", "-h", "--help":
		usage(0)

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		usage(2)
	}
}
