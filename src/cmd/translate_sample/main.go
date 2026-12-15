package main

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

const (
	cmd          = "./llama/llama-server --port 8080 --host 0.0.0.0 -lv 3 -ngl 0 -c 4096 --temp 1.0 --top-p 0.95 --top-k 20 --min-p 0.00 -fa on -m ./gguf/HY-MT2-7B-Q8_0.gguf"
	templateFile = "assets/hy_mt2.txt"
)

func termOnError(err error) {
	if err != nil {
		log.Fatal(err.Error())
	}
}

var translate_prompt *template.Template

func init() {
	text, err := template.ParseFiles(templateFile)
	termOnError(err)
	translate_prompt = text
}

type Lang = int

const (
	PL Lang = iota
	Eng
)

func prompt(p string) string {
	subs := map[string]string{
		"TARGET_LANG": "English",
		"TEXT":        p,
	}
	var strB bytes.Buffer
	err := translate_prompt.Execute(&strB, subs)
	termOnError(err)
	return strB.String()
}

func userText() string {
	if len(os.Args) < 2 {
		fmt.Printf("!!! to litte args, using default\n")
		return "wuja paraduje w szlafmycy"
	}
	return strings.Join(os.Args[1:], " ")
}

func main() {
	uTxt := userText()
	ctx, _ := context.WithCancel(context.Background())

	argv := strings.Split(cmd, " ")
	cmdol := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmdol.Dir = "../ai"

	var redirct io.Writer
	// redirct = os.Stdout
	cmdol.Stderr = redirct
	cmdol.Stdout = redirct

	if err := cmdol.Start(); err != nil {
		fmt.Printf("!!! start error | %s\n", err.Error())
		return
	}
	defer func() {
		_ = cmdol.Process.Signal(os.Interrupt)
		status, err := cmdol.Process.Wait()
		if err != nil {
			fmt.Printf("!!! exit code was %w\n", err.Error())
			return

		}
		code := status.ExitCode()
		fmt.Printf("exit code was: %d\n", code)
	}()

	time.Sleep(time.Second * 5)

	if err := submain(uTxt); err != nil {
		fmt.Printf("!!! sumain failed | err was %s\n", err.Error())
	}
	time.Sleep(time.Second * 5)

}

var apiLink = "http://0.0.0.0:8080/v1"

func submain(uText string) error {

	var netClient = http.DefaultClient
	aiClient := openai.NewClient(
		option.WithBaseURL(apiLink),
		// option.WithBaseURL("https://mtls.api.openai.com/v1"),
		option.WithHTTPClient(netClient),
	)
	fmt.Printf("+++ befoere models\n")
	query := prompt(uText)

	stream := aiClient.Chat.Completions.NewStreaming(context.Background(), openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(query),
		},
	})

	for stream.Next() {
		chunk := stream.Current()
		token := chunk.Choices[0].Delta.Content
		fmt.Printf("%s", token)
	}
	fmt.Printf("\n")

	return nil
}

func raw() error {
	resp, err := http.Get(apiLink + "/models")
	if err != nil {
		return fmt.Errorf("get failed | %w", err)
	}

	stat := resp.Status
	fmt.Printf("models status %s\n", stat)

	bNum, err := io.Copy(os.Stdout, resp.Body)
	if err != nil {
		return fmt.Errorf("copy failed | %w", err)

	}
	fmt.Printf("+++ writen %d to stdout\n", bNum)
	return nil
}
