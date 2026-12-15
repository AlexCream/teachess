package openings

import "strings"

// Nombres de las familias de aperturas más conocidas.
var families = map[string]string{
	"Sicilian Defense":              "Defensa Siciliana",
	"Ruy Lopez":                     "Apertura Española",
	"French Defense":                "Defensa Francesa",
	"Queen's Gambit":                "Gambito de Dama",
	"Italian Game":                  "Apertura Italiana",
	"English Opening":               "Apertura Inglesa",
	"King's Gambit":                 "Gambito de Rey",
	"King's Indian Defense":         "Defensa India de Rey",
	"Caro-Kann Defense":             "Defensa Caro-Kann",
	"Nimzo-Indian Defense":          "Defensa Nimzoindia",
	"Queen's Pawn Game":             "Apertura de Peón de Dama",
	"Queen's Pawn":                  "Peón de Dama",
	"Semi-Slav Defense":             "Defensa Semieslava",
	"Dutch Defense":                 "Defensa Holandesa",
	"Benoni Defense":                "Defensa Benoni",
	"Grünfeld Defense":              "Defensa Grünfeld",
	"Neo-Grünfeld Defense":          "Defensa Neo-Grünfeld",
	"Queen's Indian Defense":        "Defensa India de Dama",
	"Queen's Indian Accelerated":    "Defensa India de Dama Acelerada",
	"Pseudo Queen's Indian Defense": "Defensa Pseudo India de Dama",
	"Alekhine Defense":              "Defensa Alekhine",
	"Scotch Game":                   "Apertura Escocesa",
	"Indian Defense":                "Defensa India",
	"East Indian Defense":           "Defensa India del Este",
	"Old Indian Defense":            "Defensa India Antigua",
	"Slav Defense":                  "Defensa Eslava",
	"Slav Indian":                   "India Eslava",
	"Petrov's Defense":              "Defensa Petrov",
	"Four Knights Game":             "Apertura de los Cuatro Caballos",
	"Three Knights Opening":         "Apertura de los Tres Caballos",
	"Zukertort Opening":             "Apertura Zukertort",
	"Scandinavian Defense":          "Defensa Escandinava",
	"Philidor Defense":              "Defensa Philidor",
	"Réti Opening":                  "Apertura Réti",
	"Nimzowitsch Defense":           "Defensa Nimzowitsch",
	"Vienna Game":                   "Partida Vienesa",
	"Vienna Gambit":                 "Gambito Vienés",
	"Bishop's Opening":              "Apertura de Alfil",
	"Modern Defense":                "Defensa Moderna",
	"King's Pawn Game":              "Apertura de Peón de Rey",
	"King's Pawn Opening":           "Apertura de Peón de Rey",
	"King's Knight Opening":         "Apertura de Caballo de Rey",
	"Catalan Opening":               "Apertura Catalana",
	"Pirc Defense":                  "Defensa Pirc",
	"Bird Opening":                  "Apertura Bird",
	"Tarrasch Defense":              "Defensa Tarrasch",
	"Polish Opening":                "Apertura Polaca",
	"Polish Defense":                "Defensa Polaca",
	"Bogo-Indian Defense":           "Defensa Bogoindia",
	"King's Indian Attack":          "Ataque Indio de Rey",
	"Hungarian Opening":             "Apertura Húngara",
	"Center Game":                   "Apertura del Centro",
	"Danish Gambit":                 "Gambito Danés",
	"Latvian Gambit":                "Gambito Letón",
	"Ponziani Opening":              "Apertura Ponziani",
	"Trompowsky Attack":             "Ataque Trompowsky",
	"Benko Gambit":                  "Gambito Benko",
	"Englund Gambit":                "Gambito Englund",
	"London System":                 "Sistema Londres",
	"Colle System":                  "Sistema Colle",
	"Torre Attack":                  "Ataque Torre",
	"English Defense":               "Defensa Inglesa",
	"Owen Defense":                  "Defensa Owen",
	"Elephant Gambit":               "Gambito del Elefante",
	"Blackmar-Diemer Gambit":        "Gambito Blackmar-Diemer",
	"Portuguese Opening":            "Apertura Portuguesa",
	"Mexican Defense":               "Defensa Mexicana",
	"Czech Defense":                 "Defensa Checa",
	"Australian Defense":            "Defensa Australiana",
	"Basque Opening":                "Apertura Vasca",
	"Irish Gambit":                  "Gambito Irlandés",
	"Hippopotamus Defense":          "Defensa Hipopótamo",
	"Kangaroo Defense":              "Defensa Canguro",
	"Lion Defense":                  "Defensa León",
	"Rat Defense":                   "Defensa de la Rata",
	"Vulture Defense":               "Defensa Buitre",
	"Saragossa Opening":             "Apertura Zaragoza",
	"Valencia Opening":              "Apertura Valencia",
	"Dresden Opening":               "Apertura Dresde",
	"Amsterdam Attack":              "Ataque Ámsterdam",
	"Richter-Veresov Attack":        "Ataque Richter-Veresov",
	"Nimzo-Larsen Attack":           "Ataque Nimzo-Larsen",
	"Rapport-Jobava System":         "Sistema Rapport-Jobava",
	"Blumenfeld Countergambit":      "Contragambito Blumenfeld",
	"Robatsch Defense":              "Defensa Robatsch",
	"St. George Defense":            "Defensa San Jorge",
	"Formation":                     "Formación",
}

// Tipo de línea (último sustantivo) y su género en español.
var kinds = map[string]struct {
	es       string
	feminine bool
}{
	"Variation":     {"variante", true},
	"Attack":        {"ataque", false},
	"Gambit":        {"gambito", false},
	"Countergambit": {"contragambito", false},
	"Defense":       {"defensa", true},
	"System":        {"sistema", false},
	"Line":          {"línea", true},
	"Formation":     {"formación", true},
	"Trap":          {"trampa", true},
	"Opening":       {"apertura", true},
	"Game":          {"partida", true},
}

// Adjetivos: masculino y femenino.
var adjectives = map[string][2]string{
	"Classical":   {"clásico", "clásica"},
	"Modern":      {"moderno", "moderna"},
	"Closed":      {"cerrado", "cerrada"},
	"Open":        {"abierto", "abierta"},
	"Symmetrical": {"simétrico", "simétrica"},
	"Normal":      {"normal", "normal"},
	"Reversed":    {"invertido", "invertida"},
	"Old":         {"antiguo", "antigua"},
	"Deferred":    {"diferido", "diferida"},
	"Accepted":    {"aceptado", "aceptada"},
	"Declined":    {"rehusado", "rehusada"},
	"Refused":     {"rehusado", "rehusada"},
	"Accelerated": {"acelerado", "acelerada"},
	"Exchange":    {"del cambio", "del cambio"},
	"Advance":     {"del avance", "del avance"},
	"Fianchetto":  {"fianchetto", "fianchetto"},
	"Main":        {"principal", "principal"},
	"Spanish":     {"español", "española"},
	"Hungarian":   {"húngaro", "húngara"},
	"Sicilian":    {"siciliano", "siciliana"},
	"Orthodox":    {"ortodoxo", "ortodoxa"},
	"Italian":     {"italiano", "italiana"},
	"English":     {"inglés", "inglesa"},
	"French":      {"francés", "francesa"},
	"Dutch":       {"holandés", "holandesa"},
	"Indian":      {"indio", "india"},
	"Russian":     {"ruso", "rusa"},
	"Swiss":       {"suizo", "suiza"},
	"Polish":      {"polaco", "polaca"},
}

// Nombres compuestos que se traducen tal cual (antes de separar palabras).
var phrases = strings.NewReplacer(
	"Two Knights", "de los Dos Caballos",
	"Three Knights", "de los Tres Caballos",
	"Four Knights", "de los Cuatro Caballos",
	"London", "Londres",
	"Pawn Return", "de devolución del peón",
	"Queen's", "de Dama",
	"King's", "de Rey",
)

// Translate pasa un nombre de Lichess al español. Lo que no conoce
// (nombres propios) se deja igual.
func Translate(en string) string {
	family, rest, hasRest := strings.Cut(en, ": ")
	out := translateFamily(family)
	if !hasRest {
		return out
	}
	var parts []string
	for _, seg := range strings.Split(rest, ", ") {
		parts = append(parts, translateSegment(seg))
	}
	return out + ": " + strings.Join(parts, ", ")
}

func translateFamily(f string) string {
	base, with, hasWith := strings.Cut(f, ", with ")
	suffix := ""
	for _, s := range []string{" Accepted", " Declined"} {
		if strings.HasSuffix(base, s) {
			suffix = s[1:]
			base = strings.TrimSuffix(base, s)
		}
	}
	es, ok := families[base]
	if !ok {
		es = translateSegment(base)
		es = strings.ToUpper(es[:1]) + es[1:]
	}
	if suffix != "" {
		fem := strings.HasPrefix(es, "Defensa") || strings.HasPrefix(es, "Apertura") || strings.HasPrefix(es, "Partida")
		adj := adjectives[suffix][0]
		if fem {
			adj = adjectives[suffix][1]
		}
		es += " " + strings.ToUpper(adj[:1]) + adj[1:]
	}
	if hasWith {
		es += ", con " + with
	}
	return es
}

// translateSegment: "Najdorf Variation" -> "variante Najdorf",
// "Classical Variation" -> "variante clásica", "Main Line" -> "línea principal".
func translateSegment(seg string) string {
	words := strings.Fields(phrases.Replace(seg))
	if len(words) == 0 {
		return seg
	}
	last := words[len(words)-1]
	k, ok := kinds[last]
	if !ok {
		// Sin sustantivo (p. ej. "Accepted"): traducir los adjetivos sueltos.
		for i, w := range words {
			if a, ok := adjectives[w]; ok {
				words[i] = a[0]
			}
		}
		return strings.Join(words, " ")
	}
	var adjs, names []string
	for _, w := range words[:len(words)-1] {
		if a, ok := adjectives[w]; ok {
			if k.feminine {
				adjs = append(adjs, a[1])
			} else {
				adjs = append(adjs, a[0])
			}
		} else {
			names = append(names, w)
		}
	}
	out := k.es
	if len(names) > 0 {
		out += " " + strings.Join(names, " ")
	}
	if len(adjs) > 0 {
		out += " " + strings.Join(adjs, " ")
	}
	return out
}
