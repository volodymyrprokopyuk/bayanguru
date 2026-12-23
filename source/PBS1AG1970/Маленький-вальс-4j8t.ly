{{ define "rh1" }}
  g='4(\< a \af 4\! bes | \af 2.\! c=''2.)\> |
{{ end }}

{{ define "rh2" }}
  \acc { f'=''8 } d=''2. {{ .a }} | \acc { f8 } bes,='2. |
{{ end }}

{{ define "rh3" }}
  {{ .a }} e fis g a | bes a c bes a g) |
  fis='8( a ees2) | fis8( a g='2) |
{{ end }}

{{ define "lh1" }}
  \rep {{ .a }} { r4 bes@M!4 bes@M4 | } | r4 f@7!4 f@74 |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo "Tempo di valse"
  \clef treble
  \key bes \major
  \time 3/4
  \repeat segno 2 {
    \volta 1
    d''=''2.\p | bes | {{ template "rh1" }}
    d=''2. | bes | {{ template "rh1" }}
    d=''4( g f | ees d ees) | c( f ees | d c d) |
    bes='4( c d | ees d ees) | c(\> d ees | f2 \af 4\! f,='4) |

    {{ template "rh2" (w `\pp`) }}
    \duo { \acc { f''=''8 } f=''2.~ | f='' | } { g'='4( a bes | c=''2.) | }
    {{ template "rh2" (w `\f`) }}
    \duo { \acc { f''=''8 } f=''2.~ | } { g'='4 a c='' | } |
    \af 2.\! bes='2.\> \fine \bar "||"

    \volta 2
    {{ template "rh3" (w `r8\mf d,='8(`) }}
    {{ template "rh3" (w `r8\p d='8(`) }}
    r8\mf f='8( g a bes c | d g f2) |
    r8\p f=''8( g a bes c | d ees f2) |
    r8\mf f,,='8( g a bes c | d g f2) |
    r8\p\> f,='8(^\tRit g a bes c | \af 2.\! <fis,=' d'>2.) \bar "||"
  }
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key bes \major
  r4 bes@M!4-\stBass bes@M4 |
  {{ template "lh1" (w `2`) }}
  {{ template "lh1" (w `3`) }}
  r4 bes+besM! bes+besM | r bes+c@m! bes+c@m4 |
  r4 a+f@M! a+f@M4 | r4 aes+f@m! aes+f@m4 |
  r4 g+c@7! g+c@74 | r4 ges+ees@m! ges+ees@m4 |
  \rep 2 { r4 f+f7! f+f7 | }
  {{ template "lh1" (w `3`) }}
  {{ template "lh1" (w `2`) }}
  r4 bes@M! bes@M4 |

  \rep 2 {
    \rep 2 { g,=,4 gm! gm | } | g ees@7! ees74 | g=, gm! gm |
  }
  \rep 3 { ees'=4 f@M! fM4 | d= bes@M! besM4 | }
  \duo { r4 d@M! dM4 | r dM! dM | } { ees=2. | d= | }
}
{{ end }}
