{{ define "lh1" }}
  {{ .a }} fM! a a7! | bes besM! d d7! | bes g@m! {{ .b }} f@M! |
{{ end }}

{{ define "rightHand" }}
\relative {
  \tempo Andantino
  \clef treble
  \key f \major
  \time 4/4
  \repeat volta 2 {
    c'='8\mf f f g f4 e | d8 bes' bes[ c] bes4 a |
    a='8 g a bes c a f e | d4 a' g2 |
    c,='8 f f g f4 e | d8\< <bes' d>8 8[ <c ees>] <bes d>4 \af 4\! <a c> |
    g='8 a bes[ d] c4 a | f\> g \af 2\! f='2 |

    g='8 f g a bes c bes a | g4 f a g |
    f='8\< g a[ c] bes4 a | g8 a bes[ d] \af 2\! a2 |
    f='8\f <bes d>8 8[ <c ees>] <bes d>4 <a c> |
    <a=' c>8 8 8 <bes d> <a c>4 <g bes> |
    <a=' c>8 a <gis e'>[ d'] <a c>4 a | f g f='2 |
  }
}
{{ end }}

{{ define "leftHand" }}
\relative {
  \clef bass
  \key f \major
  {{ template "lh1" (w `f,=,4-\stBass` `a=,4`) }} | g=,4 g7! c c7! |
  {{ template "lh1" (w `f,=,4-\stBass` `c=4`) }} | g+bes@M!4 c+c7!4 f+fM!2 |

  c=4 cM! g gm! | bes( b c) c7! | a f@7! d4 d7! | g, gm! a+aM! f+f7! |
  bes=,4 besM! d d7! | d d7! g, gm! | c+f@M! b=,4 c+f@M!2 |
  g+bes@M!4 c+c7!4 f+fM!2 |
}
{{ end }}
