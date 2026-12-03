
package main

func toLowerCase(s string) string {
    var builder strings.Builder
    for _, ch := range s {
     if ch >= 'A' && ch <= 'Z' {
         builder.WriteRune(ch+32)
     } else {
         builder.WriteRune(ch)
     }
    }
    return builder.String()
}