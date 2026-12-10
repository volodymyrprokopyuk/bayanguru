{{ define "rightHand" }}
\relative {
  \tempo "Andante cantabile"
  \clef treble
  \key a \minor
  \time 2/4
  \meter 1/2 #'(1)
  \repeat segno 2 {
    \volta 1
    r8\p c''=''8( gis a | f4 e | e' a,8 c | cis4 d) |
    r8 e=''8(_\dCre f b, | dis[ e] gis, a | c4.^\tRit_\dDim f,8 | b2) |
    r8^\tATem a='8( c b | f4 e)~ | e8[ fis16_\dCre gis] a b c d | dis4 e |
    r8\mf e=''8( g f | c d f_\dDim e | a,4. gis8~ |
    gis='4^\tRit a=') \fermata \fine \bar "||"

    \volta 2
    \tempo Allegretto
    g='4(\mf a8 b | c4 b8 a | b2_~ | b8 a g4) |
    a='2( | c4 e | d2 | a4\>^\tRit \af 4\! gis) |
    g='4(\mf^\tATem a8 b | c4 b8 a | b4 a8 b) |
    r8 d=''4(_\dCre f8) | b,4 a8 b | r d4( f8) |
    e=''8(\f f e c | e d c d | e4 b8 d | c4 d8 f) |
    e=''8( f e b' | e b f b | e,4 d8 f | b,4 c8 d) |
    e=''8 d c b | c_\dDim b a gis | a^\tRit g f e | e d c b= \bar "||"
  }
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key a \minor
  a,=,4(-\stBass am!) | gis( e@7!) | a4_\aSim am! | d dm! | f, d@m! |
  e'=4 a@m! | dis4 b@7! | e4 e7! | a, am! b e@7! | c4 a@m! | g4 e@m! |
  f=,4 d@m! | e'4 a@m! | e4 e7! | a,=, am!8 r \fermata \clef treble |

  c'='8-\frBass e c e | c e c e | \rep 2 { d='8 f d f=' | }
  \rep 2 { d='8 fis d fis=' | } \rep 2 { g=' g, g' g,= | }
  \rep 2 { c='8 e c e=' | }  \rep 2 { d=' f d f=' | }
  \rep 2 { dis='8 fis dis fis=' | } \rep 2 { <e gis>2 | <f a='> | }
  <e=' gis>2~ | 2 | <d a'>2~ | 2 | <e=' gis>2~ | 4 r | R2 | R2 \clef bass |
}
{{ end }}
