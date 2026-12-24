package bayanguru

func FormQuery(form, query []string) bool {
  return slices.ContainsFunc(form, func(frm string) bool {
    return slices.Contains(query, frm)
  })
}

func FrmScale(frm []string) bool {
  scl := []string{"scl", "seq", "cro"}
  return FormQuery(frm, scl)
}

func FrmArpeggio(frm []string) bool {
  arp := []string{"arp", "lng", "srt", "brk"}
  return FormQuery(frm, arp)
}

func FrmInterval(frm []string) bool {
  inv := []string{"in3", "in4", "in5", "in6", "in7", "in8"}
  return FormQuery(frm, inv)
}

func FrmChord(frm []string) bool {
  crd := []string{"cr5", "cr7"}
  return FormQuery(frm, crd)
}

func FrmPolyphony(frm []string) bool {
  pph := []string{"vo2", "vo3"}
  return FormQuery(frm, pph)
}

func FrmPolyrhythm(frm []string) bool {
  prh := []string{"syn", "tu3", "tu5", "tu6"}
  return FormQuery(frm, prh)
}

func FrmOrnament(frm []string) bool {
  orn := []string{"tre", "acc", "mor", "gru", "tri", "gli", "cad"}
  return FormQuery(frm, orn)
}

func FrmLeftHand(frm []string) bool {
  return slices.Contains(frm, "pub")
}
