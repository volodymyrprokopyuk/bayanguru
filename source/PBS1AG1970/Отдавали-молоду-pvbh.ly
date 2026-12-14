{{ define "lh1" }}
  {{ .a }} am! d dm! | a=, am! r4 |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Moderato
  \clef treble
  \key a \minor
  \time 2/4
  \partial 4 { a'='8( e' | }
  \repeat volta 2 {
    e=''8 e c b | a4) a8( e' | e e c b | a4) a8(\mf c |
    b='8 c b b | a4) a8( c | a g e g |
    \alternative {
      \volta 1 {
        a='4) a8 \sSlur nf #'((ww . 2)) ( e'='') \sSlur nf #'((ws . 4)) ( |
      }
      \volta 2 { \hSpace a,='4) \bar "|." }
    }
  }
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key a \minor
  \partial r { r4 | }
  {{ template "lh1" (w `a,=,8-\stBass`) }}
  {{ template "lh1" (w `a=,8`) }}
  \rep 2 { d=8 dm! e em! | a,=, am! r4 | } | a+am! %
}
{{ end }}
