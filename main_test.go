package main

import (
 "io"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestFilesAndErrors(t *testing.T) {
 dir := filepath.Join(t.TempDir(),"public")
 app,e := newApp(dir)
 if e != nil { t.Fatal(e) }
 if e = os.WriteFile(filepath.Join(dir,"hello.txt"),[]byte("Hello from Fiber v3!\n"),0600); e != nil { t.Fatal(e) }
 if e = os.Mkdir(filepath.Join(dir,"documents"),0700); e != nil { t.Fatal(e) }
 if e = os.WriteFile(filepath.Join(dir,"documents","nested.txt"),[]byte("nested content"),0600); e != nil { t.Fatal(e) }
 for _,tc := range []struct{path string;status int;body string}{
  {"/",200,"hello.txt"},
  {"/hello.txt",200,"Hello from Fiber v3!\n"},
  {"/documents/nested.txt",200,"nested content"},
  {"/missing.txt",404,"Файл или каталог не найден"},
 } {
  t.Run(tc.path,func(t *testing.T){
   r,e := app.Test(httptest.NewRequest("GET",tc.path,nil))
   if e != nil { t.Fatal(e) }
   defer r.Body.Close()
   b,e := io.ReadAll(r.Body)
   if e != nil { t.Fatal(e) }
   if r.StatusCode != tc.status || !strings.Contains(string(b),tc.body) { t.Fatalf("%d %q",r.StatusCode,b) }
  })
 }
}
