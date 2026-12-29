\version "2.27.6"

% Logo
bayanURL = "https://bayanguru.org"
bayanLogo = \markup \serif \bold \concat {
  \magnify #0.75 \musicglyph "clefs.G"
  \magnify #1.45 { \rotate #30 Б \lower #0.35 а \raise #0.35 я \rotate #-30 Н }
  \magnify #0.85 { \raise #0.75 \musicglyph "clefs.F" }
}
logoURL = \markup {
  \with-url \bayanURL \bayanLogo \fontsize #1 \with-url \bayanURL \bayanURL
}

% Bass
stBass = \markup \larger \box Г % Готовий бас = stradella bass
puBass = \markup \larger \box Б % Чистий бас = pure bass
frBass = \markup \larger \box В % Виборна система = free bass

% Chord bound to a different bass note
bound = #(define-music-function (root chord) (ly:pitch? ly:music?)
  #{
    \afterGrace 1/4 #chord {
      \fixed c { \once \hide Stem \parenthesize $root 4 }
    }
  #}
)

% Pitch
pOss = \markup \italic ossia

% Articulation
aSim = \markup \italic simile
aLeg = \markup \italic legato
aNLeg = \markup \italic "non legato"
aSta = \markup \italic staccato
aTen = \markup \italic \center-align "ten."
aMar = \markup \italic marcato
aDol = \markup \italic dolce
aEsp = \markup \italic espressivo
aLAssai = \markup \italic "leggiero assai"
aPes = \markup \italic pesante

% Dynamic
dCre = \markup \lower #3 \italic "cresc."
dDim = \markup \lower #3 \italic "dim."

#(define-markup-command (dAlt layout props d1 d2) (markup? markup?)
  (interpret-markup layout props
    #{
      \markup \concat {
        \dynamic #d1 \bold \italic ( \dynamic #d2 \bold \italic )
      }
    #}
  )
)

% Tempo
tRit = "rit."
tRal = "rall."
tLarg = "allarg."
tATem = "a tempo"
tAcc = "accel."
tSos = "sost."
tTen = "ten."

% Segno section
barFermata = \mark \markup \musicglyph #"scripts.ufermata"
barSegno = \mark \markup \segno
segnoTrio = \markup { \fontsize #2 "Trio" }
segnoCoda = \markup { \fontsize #2 "Coda" }

segnoRep = #(define-music-function (a b) (markup? markup?)
  #{
    \tweak direction #DOWN \textEndMark \markup {
      \italic \right-column { #a #b }
    }
  #}
)

segnoDC = \segnoRep \markup { D.C. al \coda } "e poi la Coda"
segnoDS = \segnoRep \markup { D.S. \segno al \coda } "e poi la Coda"

% Bars
l = \bar "|" % For \timeAbbrev
\defineBarLine "!!" #'("!!" "!!" "!!")

keyCancelChangeBar = \once {
  \override Score.BreakAlignment.break-align-orders =
  #(make-vector 3 '(
    left-edge
    staff-ellipsis
    cue-end-clef
    ambitus
    breathing-sign
    signum-repetitionis
    clef
    cue-clef
    key-cancellation
    key-signature
    staff-bar
    time-signature
    custos
  ))
  \override Staff.KeyCancellation.extra-spacing-width = #'(-1.5 . 0)
}

keyCancelBarChange = \once {
  \override Score.BreakAlignment.break-align-orders =
  #(make-vector 3 '(
    left-edge
    staff-ellipsis
    cue-end-clef
    ambitus
    breathing-sign
    signum-repetitionis
    clef
    cue-clef
    key-cancellation
    staff-bar
    key-signature
    time-signature
    custos
  ))
  \override Staff.KeyCancellation.extra-spacing-width = #'(-1.5 . 0)
}

% Aliases
acc = #acciaccatura
af = #after

% Meter
meter = #(define-music-function (scope moment beat)
  ((symbol? 'Staff) fraction? list?)
  #{
    \set #scope .beamExceptions = #'()
    \set #scope .beatBase = #(/ (car moment) (cdr moment))
    \set #scope .beatStructure = #beat
  #}
)

% Repetition
rep = #(define-music-function (n mus) (integer? ly:music?)
  #{ \repeat unfold #n { #mus } #}
)

% Voices
duo = #(define-music-function (vone vtwo) (ly:music? ly:music?)
  #{
    <<
      \new Voice = voiceOne \relative { \voiceOne #vone }
      \new Voice = voiceTwo \relative { \voiceTwo #vtwo }
    >>
  #}
)

trio = #(define-music-function (vone vtwo vthree)
  (ly:music? ly:music? ly:music?)
  #{
    <<
      \new Voice = voiceOne \relative { \voiceOne #vone }
      \new Voice = voiceTwo \relative { \voiceTwo #vtwo }
      \new Voice = voiceThree \relative { \voiceThree #vthree }
    >>
  #}
)

% Volta
hSpace = \once \override NoteHead.extra-spacing-width = #'(-2.5 . 0)

% Slur open towards a bar line
#(define ((open-slur dir) slur)
  (let* ((sys (ly:grob-system slur))
         (x-of (lambda (grob) (ly:grob-relative-coordinate grob sys X)))
         (sgn (ly:grob-property slur 'direction))
         (pts (ly:slur::calc-control-points slur))
         (pts (if (= dir RIGHT) pts (reverse pts))) ; Closed end first
         (note (x-of (ly:item-get-column (ly:spanner-bound slur dir))))
         (bars (filter (lambda (col) ; Bar lines beyond the open end
             (and (eq? #t (ly:grob-property col 'non-musical))
                  (not (interval-empty? (ly:grob-extent col col X)))
                  (> (* dir (- (x-of col) note)) 0)))
           (ly:grob-array->list (ly:grob-object sys 'columns)))))
    (if (null? bars) (ly:slur::calc-control-points slur)
      (let* ((edges (map (lambda (col)
                 (* dir (interval-index (ly:grob-extent col sys X) (- dir))))
               bars))
             (x0 (car (first pts)))
             (x1 (- (* dir (- (apply min edges) 0.4)) (x-of slur)))
             (dx (- x1 x0))
             (y0 (cdr (first pts)))
             (y1 (+ (cdr (last pts)) (* sgn 0.5)))
             (top (* sgn (max (* sgn (cdr (second pts)))
                              (* sgn (cdr (third pts)))
                              (+ (max (* sgn y0) (* sgn y1)) 0.6))))
             (new (list (cons x0 y0)
                        (cons (+ x0 (* 0.3 dx)) top)
                        (cons (+ x0 (* 0.7 dx)) top)
                        (cons x1 y1))))
        (if (= dir RIGHT) new (reverse new))
      )
    )
  )
)
slurOut = \tweak control-points #(open-slur RIGHT) \etc
slurIn = \tweak control-points #(open-slur LEFT) \etc

sSlur = #(define-music-function (dir prs mus) (symbol? alist? ly:music?)
  (let* ((bs (assoc-get 'wb prs 2.0)) ;; Vertical base line
         (sh (assoc-get 'ws prs 0.5)) ;; Horizontal shift
         (wd (assoc-get 'ww prs 1.0)) ;; Slur width
         (ht (assoc-get 'wh prs 1.0)) ;; Slur height
         (dt (assoc-get 'wd prs 0.0)) ;; Vertical delta
         (sign (if (memq dir '(nf nb)) 1 -1)) ;; n = above, u = below
         (back (memq dir '(nb ub))) ;; f = forward, b = backward
         (xs (map (lambda (n) (+ sh (* wd (if back (- n 3) n)))) (iota 4)))
         (ys (list bs (+ bs ht) (+ bs ht) (+ bs dt))))
    (tweak 'control-points
      (map (lambda (x y) (cons x (* sign y))) xs (if back (reverse ys) ys))
      mus)
  )
)

% Turns
markupInsideSlur = {
  \once \override TextScript.outside-staff-priority = ##f
  \once \override TextScript.avoid-slur = #'inside
}

#(define-markup-command (uTurn layout props up) (markup?)
  (interpret-markup layout props
    #{
      \markup \center-column {
         \raise #-1 \teeny #up
         \musicglyph "scripts.turn"
      }
    #}
  )
)

#(define-markup-command (dTurn layout props down) (markup?)
  (interpret-markup layout props
  #{
    \markup \center-column {
      \musicglyph "scripts.turn"
      \lower #-1 \teeny #down
    }
  #}
))

#(define-markup-command (udTurn layout props up down) (markup? markup?)
  (interpret-markup layout props
  #{
    \markup \center-column {
      \raise #-1 \teeny #up
      \musicglyph "scripts.turn"
      \lower #-1 \teeny #down
    }
  #}
))

% Lyrics
#(define-markup-list-command (lyrColumns layout props cols args)
  (index? markup-list?)
  (define (verses args)
    (if (null? args) '()
      (cons (interpret-markup layout props
          #{ \markup \line { \vspace #1.5 #(car args) #(cadr args) } #})
        (verses (cddr args)))))
  (define (width cell) (interval-end (ly:stencil-extent cell X)))
  (define (fit cell wd) ; Same width for all cells in a column
    (make-stencil-markup
      (ly:make-stencil (ly:stencil-expr cell) (cons 0 wd)
        (ly:stencil-extent cell Y))))
  (let* ((cells (verses args))
         (rows (ceiling-quotient (length cells) cols))
         (cell (lambda (row col)
           (let ((i (+ row (* col rows))))
             (if (< i (length cells)) (list-ref cells i) empty-stencil))))
         (widths (map (lambda (col)
           (apply max 0 (map width (filter (lambda (c) (not (ly:stencil-empty? c)))
             (map (lambda (row) (cell row col)) (iota rows))))))
           (iota cols))))
    (interpret-markup-list layout props
      (map (lambda (row)
        #{
          \markup \fill-line {
            \override #'(word-space . 10)
            \line #(map (lambda (col) (fit (cell row col) (list-ref widths col)))
              (iota cols))
          }
        #})
        (iota rows)
      )
    )
  )
)

#(define-markup-command (lyrRep layout props lyr n)
  (markup? markup?)
  (interpret-markup layout props
  #{
    \markup { \line { #lyr \hspace #3 \italic \concat { (#n) } } }
  #}
))

#(define-markup-command (lyrChorus layout props) ()
  (interpret-markup layout props
  #{
    \markup { \hspace #5 \italic Приспів }
  #}
))

% TOC
tocSection = #(define-music-function
  (label text) (symbol-list-or-symbol? markup?)
  (add-toc-item! 'tocSectionMarkup text label)
)

\layout {
  \context {
    \Score
    \omit BarNumber
    \override DynamicLineSpanner.staff-padding = #3
  }
  \context {
    \Staff
    \numericTimeSignature
  }
  \context {
    \Voice
    \override TupletBracket.span-all-note-heads = ##t
  }
}

\paper {
  indent = 8

  % top-margin = 8
  % bottom-margin = 8
  % left-margin = 12
  % right-margin = 12

  two-sided = ##t
  inner-margin = 12
  outer-margin = 12
  binding-offset = 6

  oddHeaderMarkup = \markup \null
  evenHeaderMarkup = \markup \null

  scoreTitleMarkup = \markup \column {
    \fill-line { \fontsize #5 \bold \fromproperty #'header:tit }
    \vspace #0.2
    \fill-line { \fontsize #2 \fromproperty #'header:sub }
    \vspace #0.2
    {{ if .Meta }}
      \fill-line {
        \line {
          \caps id: \bold \concat { \fromproperty #'header:id "," }
          \caps org: \bold \concat { \fromproperty #'header:org "," }
          \caps sty: \bold \concat { \fromproperty #'header:sty "," }
          \caps gnr: \bold \concat { \fromproperty #'header:gnr "," }
          \caps ton: \bold \concat { \fromproperty #'header:ton "," }
          \caps frm: \bold \concat { \fromproperty #'header:frm "," }
          \caps bss: \bold \concat { \fromproperty #'header:bss "," }
          \caps lvl: \bold \fromproperty #'header:lvl
        }
      }
      \vspace #0.2
    {{ end }}
    \fill-line {
      \fontsize #1 \italic \fromproperty #'header:arr
      \fontsize #1 \italic \fromproperty #'header:com
    }
  }
}

{{ define "pieceTOCItem" }}
  \markup {
    \caps id: "{{ .ID }}" "{{ .Tit }}"
    {{ if .Com }} \italic "{{ .Com }}" {{ end }}
    {{ if .Arr }} \italic "{{ .UkrArt }}{{ .Arr }}" {{ end }}
    {{ if .Aut }} \italic "{{ .Aut }}" {{ end }}
  }
{{ end }}

{{ define "bayan" }}
  \new PianoStaff = bayan <<
    \new Staff = rightHand { {{ .RightHand }} }
    \new Staff = leftHand { {{ .LeftHand }} }
  >>
{{ end }}

{{ define "pieceScore" }}
  \score {
    \header {
      tit = "{{ .Tit }}"
      sub = "{{ .Sub }}"
      com = "{{ .Com }}"
      arr = "{{ .UkrArt }}{{ .Arr }}"
      id = "{{ .ID }}"
      org = "{{ .Org }}"
      sty = "{{ .Sty }}"
      gnr = "{{ .Gnr }}"
      ton = "{{ .Ton | join ` ` }}"
      frm = "{{ .Frm | join ` ` }}"
      bss = "{{ .Bss | join ` ` }}"
      lvl = "{{ .Lvl }}"
    }
    {{ if eq .Ens "sol" }}
      {{ template "bayan" . }}
    {{ end }}
    {{ if eq .Ens "duo" }}
      <<
        \new PianoStaff = bayanOne <<
          \new Staff = rightHandOne { {{ .RightHandOne }} }
          \new Staff = leftHandOne { {{ .LeftHandOne }} }
        >>
        \new PianoStaff = bayanTwo <<
          \new Staff = rightHandTwo { {{ .RightHandTwo }} }
          \new Staff = leftHandTwo { {{ .LeftHandTwo }} }
        >>
      >>
    {{ end }}
    {{ if eq .Ens "vc1" }}
      <<
        \new ChoirStaff = choir <<
          \override ChoirStaff.SystemStartBracket.collapse-height = #4
          \new Staff = vocal { {{ .Vocal }} }
        >>
        {{ template "bayan" . }}
      >>
    {{ end }}
    {{ if eq .Ens "vc2" }}
      <<
        \new ChoirStaff = choir <<
          \new Staff = vocalOne { {{ .VocalOne }} }
          \new Staff = vocalTwo { {{ .VocalTwo }} }
        >>
        {{ template "bayan" . }}
      >>
    {{ end }}
  }
  {{ if .Lyrics }}
    \paper {
      page-breaking = #ly:minimal-breaking
    }
    {{ if .Aut }}
      \markup \fill-line { \null \italic "{{ .Aut }}" }
      \noPageBreak
    {{ end }}
    \markuplist { {{ .Lyrics }} }
  {{ end }}
{{ end }}

{{ block "piece" . }} {{ end }}
{{ block "book" . }} {{ end }}
