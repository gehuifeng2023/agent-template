package converter
import("archive/zip";"context";"encoding/xml";"fmt";"io";"os";"path/filepath";"strings")
type Converter interface{Support(string)bool;Convert(context.Context,string)(string,error)}
type Registry struct{items []Converter}
func NewRegistry(items ...Converter)*Registry{return &Registry{items}}
func(r *Registry)Convert(ctx context.Context,path string)(string,error){ext:=strings.ToLower(filepath.Ext(path));for _,c:=range r.items{if c.Support(ext){return c.Convert(ctx,path)}};return "",fmt.Errorf("no converter for %s",ext)}
type TextConverter struct{Ext string;Title string}
func(c TextConverter)Support(ext string)bool{return ext==c.Ext}
func(c TextConverter)Convert(_ context.Context,path string)(string,error){b,e:=os.ReadFile(path);if e!=nil{return "",e};return c.Title+"\n\n"+string(b),nil}
type DOCXConverter struct{}
func(DOCXConverter)Support(ext string)bool{return ext==".docx"}
func(DOCXConverter)Convert(_ context.Context,path string)(string,error){z,e:=zip.OpenReader(path);if e!=nil{return "",e};defer z.Close();for _,f:=range z.File{if f.Name!="word/document.xml"{continue};r,e:=f.Open();if e!=nil{return "",e};b,e:=io.ReadAll(r);r.Close();if e!=nil{return "",e};var d struct{Text []string `xml:"body>p>r>t"`};if e:=xml.Unmarshal(b,&d);e!=nil{return "",e};return "# Word 文档\n\n"+strings.Join(d.Text," "),nil};return "",fmt.Errorf("docx document.xml not found")}
