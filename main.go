package main
import ("bufio"; "fmt"; "os"; "strings")
func main() {
	w := bufio.NewWriter(os.Stdout)
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), "="); ok {
			fmt.Fprintf(w, "%s\t%s\n", strings.TrimSpace(k), strings.Trim(v, " \""))
			w.Flush()
		}
	}
}