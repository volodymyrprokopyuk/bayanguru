{{ define "rh1" }}
  {{ .a }} c f e d c bes a) | g( a g a g4)-. d'-. |
  e,='8( f e f e4)-. c'-. | a2(-> f='4)-. r |
{{ end }}

{{ define "lh1" }}
  R1 | {{ .a }} bes+g@m!4 bes+g@m!4 r4 |
  c+d7!4 c+d7! c+d7! r | f+fM!2 r2 |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Presto
  \clef treble
  \key f \major
  \time 4/4
  {{ template "rh1" (w `a'='8(\f`) }}
  f='8( a d c b a g f) | e( f e f e4)-. c'-. |
  d,='8( e d e d4)-. g-. | c,='2 r |

  {{ template "rh1" (w `a'='8(`) }}
  c'=''8( bes a g c bes a g) | bes( a g f bes a g f) |
  e='4-. <e d'>4-. 4-. e-. | f='2 r \bar "|."
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key f \major
  {{ template "lh1" (w `bes+g@m!4-\stBass`) }}
  R1 | g+c@M!4 g+c@M!4 g+c@M!4 r4 |
  g+gM! g+gM! g+gM! r4 | c@M!4( g,=,4 c=)-. r |
  {{ template "lh1" (w `bes+g@m!4-\stBass`) }}
  d=4 bes@M! d4 bes@M! | c4 f@M! c4 f@M! |
  c+cM! c+c7! c+c7! c+c7! | f+fM!2 r2 |
}
{{ end }}
