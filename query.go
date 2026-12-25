package bayanguru

import "slices"

func containsAny(form, query []string) bool {
  return slices.ContainsFunc(form, func(frm string) bool {
    return slices.Contains(query, frm)
  })
}

func hasScale(frm []string) bool {
  scl := []string{Scale, Sequence, Chromatic}
  return containsAny(frm, scl)
}

func hasArpeggio(frm []string) bool {
  arp := []string{
    Arpeggio, LongArpeggio, ShortArpeggio, BrokenArpeggio,
  }
  return containsAny(frm, arp)
}

func hasInterval(frm []string) bool {
  inv := []string{
    Interval2, Interval3, Interval4, Interval5,
    Interval6, Interval7, Interval8,
  }
  return containsAny(frm, inv)
}

func hasChord(frm []string) bool {
  crd := []string{Chord5, Chord7}
  return containsAny(frm, crd)
}

func hasPolyphony(frm []string) bool {
  pph := []string{Voice2, Voice3}
  return containsAny(frm, pph)
}

func hasPolyrhythm(frm []string) bool {
  prh := []string{
    Tuplet3, Tuplet5, Tuplet6, Syncopation,
  }
  return containsAny(frm, prh)
}

func hasOrnament(frm []string) bool {
  orn := []string{
    Repetition, Tremolo, Acciaccatura, Mordent, Grupetto,
    Trill, Glissando, Cadenza,
  }
  return containsAny(frm, orn)
}

func mapFilter[T any](
  itemMap map[string]*T, pred func (item *T) bool,
) []*T {
  var items []*T
  for _, item := range itemMap {
    if pred(item) {
      items = append(items, item)
    }
  }
  return items
}
