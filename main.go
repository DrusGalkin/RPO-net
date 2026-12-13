package main

import (
 "bufio"
 "errors"
 "fmt"
 "ftp-lab/client"
 "io"
 "os"
 "path"
 "path/filepath"
 "strings"
)

// Quoted paths may contain spaces; backslashes stay literal.
func parse(line string) ([]string, error) {
 var fields []string
 var word strings.Builder
 var quote rune
 started := false
 for _, r := range line {
  if quote != 0 {
   if r == quote { quote = 0 } else { word.WriteRune(r) }
   started = true
   continue
  }
  switch r {
  case '\'', '"':
   quote = r
   started = true
  case ' ', '\t':
   if started {
    fields = append(fields, word.String())
    word.Reset()
    started = false
   }
  default:
   word.WriteRune(r)
   started = true
  }
 }
 if quote != 0 { return nil, errors.New("Незакрытая кавычка") }
 if started { fields = append(fields, word.String()) }
 return fields, nil
}

func run(input io.Reader, out io.Writer) {
 var c client.Client
 defer c.Close()
 scanner := bufio.NewScanner(input)
 fmt.Fprintln(out, "FTP: connect, login, list, get, put, quit. Пути с пробелами заключайте в кавычки.")
 for {
  fmt.Fprint(out, "> ")
  if !scanner.Scan() { break }
  args, e := parse(scanner.Text())
  if e != nil { fmt.Fprintln(out,e); continue }
  if len(args) == 0 { continue }
  var err error
  switch args[0] {
  case "connect":
   if len(args) != 2 { fmt.Fprintln(out,"Использование: connect <host:port>"); continue }
   err = c.Connect(args[1])
   if err == nil { fmt.Fprintln(out,"Соединение установлено") }
  case "login":
   if len(args) != 3 { fmt.Fprintln(out,"Использование: login <user> <pass>"); continue }
   err = c.Login(args[1],args[2])
   if err == nil { fmt.Fprintln(out,"Авторизация выполнена") }
  case "list":
   if len(args) != 1 { fmt.Fprintln(out,"Использование: list"); continue }
   entries,e := c.List()
   err = e
   if e == nil {
    for _,entry := range entries { fmt.Fprintf(out,"%s\t%d\n",entry.Name,entry.Size) }
   }
  case "get":
   if len(args) < 2 || len(args) > 3 { fmt.Fprintln(out,"Использование: get <remote> [local]"); continue }
   local := path.Base(args[1])
   if len(args) == 3 { local = args[2] }
   err = c.Get(args[1],local)
   if err == nil { fmt.Fprintln(out,"Скачано:",local) }
  case "put":
   if len(args) < 2 || len(args) > 3 { fmt.Fprintln(out,"Использование: put <local> [remote]"); continue }
   remote := filepath.Base(args[1])
   if len(args) == 3 { remote = args[2] }
   err = c.Put(args[1],remote)
   if err == nil { fmt.Fprintln(out,"Загружено:",remote) }
  case "quit":
   if len(args) != 1 { fmt.Fprintln(out,"Использование: quit"); continue }
   if e := c.Close(); e != nil { fmt.Fprintln(out,"Ошибка закрытия:",e) }
   fmt.Fprintln(out,"До свидания")
   return
  default:
   fmt.Fprintln(out,"Неизвестная команда. Доступны: connect, login, list, get, put, quit.")
  }
  if err != nil { fmt.Fprintln(out,err) }
 }
 if e := scanner.Err(); e != nil { fmt.Fprintln(out,"Ошибка ввода:",e) }
}
func main() { run(os.Stdin,os.Stdout) }
