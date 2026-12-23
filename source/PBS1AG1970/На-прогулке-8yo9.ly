{{ define "rh1" }}
  r8 g'='4.~ | g8 a16 b c8 b16 a | g8 e g4 | r8 {{ .a }} g a8 g16 {{ .a }} |
{{ end }}

{{ define "lh1" }}
  \rep {{ .a }} { c=8 cM! cM g=, | }
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Allegretto
  \clef treble
  \key c \major
  \time 2/4
  R2\mf | R2 |
  {{ template "rh1" (w `f='16`) }}
  e='8 c4 e8~ | e d16 c d8 a | c2~ | c='2 |
  {{ template "rh1" (w `fis='16`) }}
  b='8 g4 b8~ | b a16 b c8 b16 c | d2~\> | \af 4.\! d=''4. r8 |

  \repeat volta 2 {
    a='8(\p d d4~ | d8 e16 d c8 b | c b16 c a4~ | a4.) r8 |
    a='8( d d4~ | d8 e16 d c8 a | b4. a16 b | \af 2\! g2)\> |
    r8\mf g='4.~ | g8 a16 b c8 b16 a | g8 e c'4~ |
    c=''8 b16 c d8_\dCre c16 d | e8 c g'4~ |
    g=''8 a16 b c8 d16 a | c2~ | c='''4\f r |
  }
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key c \major
  \meter 1/2 #'(1)
  c=8-\stBass cM! cM g | {{ template "lh1" (w `12`) }}
  c=4 b | e8 em! em b | e em! d[ d7!] | g, gM! gM d' | g,=, gM! gM r |

  f=,8[ d@m! dm8 dm] | e' e7! e7 e7 | a, am! am e' | c b a g |
  f=,8[ d@m! dm8 dm] | f d@m! fis8 d@7! | g8 gm! gm d' |
  g,=,8 f' e d | {{ template "lh1" (w `7`) }} | c=4 r |
}
{{ end }}
