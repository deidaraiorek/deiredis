package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

type Value struct {
	Type string
	Data interface{}
}

type RedisServer struct {
	Address string
	Port    int
	Store   map[string]Value
}

func NewRedisServer(address string, port int) *RedisServer {
	return &RedisServer{
		Address: address,
		Port:    port,
		Store:   make(map[string]Value),
	}
}

func (s *RedisServer) Start() {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", s.Address, s.Port))
	if err != nil {
		log.Fatalf("Failed to bind to port 6379: %v", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Redis server listening on localhost:6379")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		fmt.Printf("Accepted connection from %s\n", conn.RemoteAddr())
		go s.handleClient(conn)
	}
}

func (s *RedisServer) handleClient(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		command, err := parseCommand(reader)
		if err != nil {
			fmt.Printf("Connection closed: %v\n", err)
			break
		}

		response := s.handleCommand(command)
		conn.Write([]byte(response))
	}
}

func parseCommand(reader *bufio.Reader) ([]string, error) {
	typeByte, err := reader.ReadByte()
	if err != nil {
		return nil, err
	}

	if typeByte != '*' {
		return nil, fmt.Errorf("expected array, got: %c", typeByte)
	}

	line, _ := reader.ReadString('\n')
	var arraySize int
	fmt.Sscanf(line, "%d\r\n", &arraySize)

	elements := make([]string, arraySize)
	for i := 0; i < arraySize; i++ {
		element, err := readBulkString(reader)
		if err != nil {
			return nil, err
		}
		elements[i] = element
	}
	return elements, nil
}

func readBulkString(reader *bufio.Reader) (string, error) {
	reader.ReadByte()

	lengthLine, _ := reader.ReadString('\n')
	var strLen int
	fmt.Sscanf(lengthLine, "%d\r\n", &strLen)

	content := make([]byte, strLen)
	reader.Read(content)

	reader.ReadByte()
	reader.ReadByte()

	return string(content), nil
}

func (s *RedisServer) handleCommand(command []string) string {
	if len(command) == 0 {
		return "-ERR empty command\r\n"
	}

	cmd := strings.ToUpper(command[0])
	switch cmd {
	case "PING":
		return "+PONG\r\n"
	case "ECHO":
		if len(command) < 2 {
			return "-ERR wrong number of arguments for 'ECHO' command\r\n"
		}
		msg := command[1]
		return fmt.Sprintf("$%d\r\n%s\r\n", len(msg), msg)
	case "SET":
		if len(command) < 3 {
			return "-ERR wrong number of arguments for 'SET' command\r\n"
		}
		key := command[1]
		value := command[2]
		s.Store[key] = Value{Type: "string", Data: value}
		return "+OK\r\n"
	case "GET":
		if len(command) < 2 {
			return "-ERR wrong number of arguments for 'GET' command\r\n"
		}
		key := command[1]
		val, exists := s.Store[key]
		if !exists || val.Type != "string" {
			return "$-1\r\n"
		}
		strVal := val.Data.(string)
		return fmt.Sprintf("$%d\r\n%s\r\n", len(strVal), strVal)
	default:
		return "-ERR unknown command\r\n"
	}
}
