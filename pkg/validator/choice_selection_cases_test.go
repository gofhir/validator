package validator

// Plan docs/plans/2026-12-20-choice-variant-selection.md (v4, §5 y §12), paso 5: los casos de TestChoiceSelection.
//
// Cada caso es una sonda de docs/plans/evidence/2026-12-20-choice-variant-selection/manifest (copiada en
// testdata/choice_selection) y lo que HL7 7.0.8 mide en ella (summary-hl7.txt, copiado junto a las sondas), en R4, R4B y
// R5. Los descartes (disc) son: el dueño tal como gofhir lo escribe (la ruta FHIRPath con índices; bajo la sombra de un
// primitivo, el índice del ítem), la clave literal descartada, la variante que queda y la ubicación de la clave en la
// fuente (línea:columna; la columna sigue la convención de gofhir, el desplazamiento justo después de la clave, y sale
// de la fuente de la sonda, no del validador) y line, la línea de summary-hl7.txt (en la sección de la versión y la sonda)
// donde HL7 informa «Unrecognized property '<clave>'»; HL7 junta en una fila los descartes idénticos (given-multi), y los
// dos citan la misma. Las desconocidas (unk) son las claves que HL7 informa y no son opciones del choice (STRUCTURE_UNKNOWN_ELEMENT en
// dueño + "." + clave).
//
// El resto de los errores no se tabula: es la línea base de main (testdata/choice_selection/main-baseline.json, una
// regresión congelada de gofhir antes de esta pieza, NO un oráculo; sus diferencias previas con HL7 quedan en ella) y el
// resultado de la pieza es exactamente baseline − gone + add + un descarte por entrada de disc (plan §3). Los issues de gone son los
// de main que desaparecen (el diagnóstico agregado y todo lo que cuelga de una clave descartada) y add los que aparecen
// además de los descartes (el mínimo de un choice cuya ganadora mal formada se descarta, que HL7 informa como
// Validation_VAL_Profile_Minimum); cada uno, ID con la clave de la invariante, expresión tal como la escribe main, y la
// línea de summary-hl7.txt que lo justifica (la del descarte, o la del mínimo). Una entrada que falta o que sobra falla.
//
// Cada versión (la clave de exp, separadas por espacio) trae lo suyo: las líneas citadas cambian de una versión a otra
// de summary-hl7.txt, y CodeableReference solo existe en la base de R4B (Extension) y de R5.

type csDisc struct {
	owner, key, kept, at string
	line                 int
}

type csUnk struct{ owner, key string }

// csChange es un issue de la línea base que desaparece (gone) o uno que aparece (add), con su línea de summary-hl7.txt.
type csChange struct {
	id, expr string
	line     int
}

type csExp struct {
	disc []csDisc
	unk  []csUnk
	gone []csChange
	// goneWarn son las advertencias de main que desaparecen (por una clave descartada: HL7 no lee la rama), con la línea del
	// «Unrecognized property» que la descarta.
	goneWarn []csChange
	add      []csChange
}

type csCase struct {
	// file es la sonda sin extensión, con su carpeta (in/ o in-profiled/)
	file, nature string
	// shadow es el nombre del primitivo bajo cuya sombra caen los dueños: HL7 omite el índice de su ítem
	// (Patient.name[0].given.extension[0], no given[1].extension[0]; plan §10.2)
	shadow string
	// rewrite es [variante que queda, "value[x]"]: HL7 nombra la elección sin tipo en el dueño de un descarte
	// interno (Observation.component[0].value[x].coding[0].extension[0])
	rewrite [2]string
	exp     map[string]csExp
}

var csCases = []csCase{
	{file: "in/bundle-entry", nature: "MANIFEST: valueString/valuePeriod en Bundle.entry.resource; HL7 descarta valuePeriod, en la ruta escrita del componente",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Bundle.entry[0].resource.component[0]", "valuePeriod", "valueString", "21:20", 3}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Bundle.entry[0].resource.component[0]", 3}},
			},
			"4.3.0": {
				disc: []csDisc{{"Bundle.entry[0].resource.component[0]", "valuePeriod", "valueString", "21:20", 355}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Bundle.entry[0].resource.component[0]", 355}},
			},
			"5.0.0": {
				disc: []csDisc{{"Bundle.entry[0].resource.component[0]", "valuePeriod", "valueString", "21:20", 714}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Bundle.entry[0].resource.component[0]", 714}},
			},
		}},
	{file: "in/bundle-resources", nature: "control (§9.4): recursos rotos en Bundle, sin opciones en competencia; HL7 no informa «Unrecognized» pero sí ele-1 del objeto que queda vacío (summary-hl7.txt:20,372,731)",
		exp: map[string]csExp{
			"4.0.1": {add: []csChange{{"CONSTRAINT_FAILED:ele-1", "Bundle.entry[2]", 20}}},
			"4.3.0": {add: []csChange{{"CONSTRAINT_FAILED:ele-1", "Bundle.entry[2]", 372}}},
			"5.0.0": {add: []csChange{{"CONSTRAINT_FAILED:ele-1", "Bundle.entry[2]", 731}}},
		}},
	{file: "in/card-loser", nature: "§9.3 cardinalidad, violación en la perdedora (answerString: null): HL7 solo informa el descarte",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "18:20", 27}},
				gone: []csChange{{"STRUCTURE_VALUE_EXPECTED", "Questionnaire.item[1].enableWhen[0].answerString", 27}},
			},
			"4.3.0": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "18:20", 379}},
				gone: []csChange{{"STRUCTURE_VALUE_EXPECTED", "Questionnaire.item[1].enableWhen[0].answerString", 379}},
			},
			"5.0.0": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "18:20", 740}},
				gone: []csChange{{"STRUCTURE_VALUE_EXPECTED", "Questionnaire.item[1].enableWhen[0].answerString", 740}},
			},
		}},
	{file: "in/card-winner", nature: "§9.3 cardinalidad, violación en la ganadora (answerBoolean: null): HL7 informa el mínimo de answer[x] (summary-hl7.txt, Validation_VAL_Profile_Minimum)",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "18:20", 31}},
				add:  []csChange{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]", 32}},
			},
			"4.3.0": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "18:20", 383}},
				add:  []csChange{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]", 384}},
			},
			"5.0.0": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "18:20", 743}},
				add:  []csChange{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]", 744}},
			},
		}},
	{file: "in/choice-permuted", nature: "§1: string/Period en dos órdenes, Quantity/CodeableConcept, tres opciones, time/dateTime, extensión que solo permite Reference",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.extension[0]", "valueReference", "valueString", "103:20", 35}, {"Observation.component[0]", "valuePeriod", "valueString", "26:17", 36}, {"Observation.component[1]", "valuePeriod", "valueString", "41:17", 37}, {"Observation.component[2]", "valueCodeableConcept", "valueQuantity", "54:26", 38}, {"Observation.component[3]", "valueBoolean", "valueString", "70:18", 39}, {"Observation.component[3]", "valueInteger", "valueString", "71:18", 40}, {"Observation.component[4]", "valueDateTime", "valueTime", "83:19", 41}, {"Observation.component[5]", "valueDateTime", "valueTime", "96:19", 42}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 36}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 37}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 38}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[3]", 39}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[4]", 41}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 42}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.extension[0]", 35}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.extension[0]", "valueReference", "valueString", "103:20", 387}, {"Observation.component[0]", "valuePeriod", "valueString", "26:17", 388}, {"Observation.component[1]", "valuePeriod", "valueString", "41:17", 389}, {"Observation.component[2]", "valueCodeableConcept", "valueQuantity", "54:26", 390}, {"Observation.component[3]", "valueBoolean", "valueString", "70:18", 391}, {"Observation.component[3]", "valueInteger", "valueString", "71:18", 392}, {"Observation.component[4]", "valueDateTime", "valueTime", "83:19", 393}, {"Observation.component[5]", "valueDateTime", "valueTime", "96:19", 394}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 388}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 389}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 390}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[3]", 391}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[4]", 393}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 394}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.extension[0]", 387}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.extension[0]", "valueReference", "valueString", "103:20", 746}, {"Observation.component[0]", "valuePeriod", "valueString", "26:17", 747}, {"Observation.component[1]", "valuePeriod", "valueString", "41:17", 748}, {"Observation.component[2]", "valueCodeableConcept", "valueQuantity", "54:26", 749}, {"Observation.component[3]", "valueBoolean", "valueString", "70:18", 750}, {"Observation.component[3]", "valueInteger", "valueString", "71:18", 751}, {"Observation.component[4]", "valueDateTime", "valueTime", "83:19", 752}, {"Observation.component[5]", "valueDateTime", "valueTime", "96:19", 753}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 747}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 748}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 749}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[3]", 750}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[4]", 752}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 753}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.extension[0]", 746}},
			},
		}},
	{file: "in/competing-choices", nature: "§1: ganadoras vacías y perdedoras vacías; HL7 no informa el objeto vacío de una perdedora",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "13:20", 57}, {"Observation.component[1]", "valueCodeableConcept", "valueQuantity", "22:29", 58}, {"Observation.component[2]", "valuePeriod", "valueString", "29:20", 59}, {"Observation.component[3]", "valuePeriod", "valueRange", "36:20", 61}, {"Observation.component[4]", "valueString", "valueQuantity", "45:20", 63}, {"Observation.component[5]", "valueRange", "valueString", "51:19", 64}, {"Observation.component[6]", "valuePeriod", "valueString", "60:20", 65}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 57}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 58}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 59}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[3]", 61}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[4]", 63}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 64}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[6]", 65}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[1].valueCodeableConcept", 58}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[2].valuePeriod", 59}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[3].valuePeriod", 61}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[5].valueRange.high", 64}, {"STRUCTURE_VALUE_EXPECTED", "Observation.component[6].valuePeriod.start", 65}},
				add:  []csChange{{"CONSTRAINT_FAILED:ele-1", "Observation.component[0].valueQuantity", 66}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[3].valueRange", 67}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[4].valueQuantity", 68}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "13:20", 409}, {"Observation.component[1]", "valueCodeableConcept", "valueQuantity", "22:29", 410}, {"Observation.component[2]", "valuePeriod", "valueString", "29:20", 411}, {"Observation.component[3]", "valuePeriod", "valueRange", "36:20", 413}, {"Observation.component[4]", "valueString", "valueQuantity", "45:20", 415}, {"Observation.component[5]", "valueRange", "valueString", "51:19", 416}, {"Observation.component[6]", "valuePeriod", "valueString", "60:20", 417}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 409}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 410}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 411}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[3]", 413}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[4]", 415}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 416}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[6]", 417}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[1].valueCodeableConcept", 410}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[2].valuePeriod", 411}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[3].valuePeriod", 413}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[5].valueRange.high", 416}, {"STRUCTURE_VALUE_EXPECTED", "Observation.component[6].valuePeriod.start", 417}},
				add:  []csChange{{"CONSTRAINT_FAILED:ele-1", "Observation.component[0].valueQuantity", 418}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[0].valueQuantity", 419}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[3].valueRange", 420}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[3].valueRange", 421}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[4].valueQuantity", 422}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[4].valueQuantity", 423}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "13:20", 766}, {"Observation.component[1]", "valueCodeableConcept", "valueQuantity", "22:29", 767}, {"Observation.component[2]", "valuePeriod", "valueString", "29:20", 768}, {"Observation.component[3]", "valuePeriod", "valueRange", "36:20", 770}, {"Observation.component[4]", "valueString", "valueQuantity", "45:20", 772}, {"Observation.component[5]", "valueRange", "valueString", "51:19", 773}, {"Observation.component[6]", "valuePeriod", "valueString", "60:20", 774}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 766}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 767}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 768}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[3]", 770}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[4]", 772}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 773}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[6]", 774}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[1].valueCodeableConcept", 767}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[2].valuePeriod", 768}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[3].valuePeriod", 770}, {"STRUCTURE_EMPTY_OBJECT", "Observation.component[5].valueRange.high", 773}, {"STRUCTURE_VALUE_EXPECTED", "Observation.component[6].valuePeriod.start", 774}},
				add:  []csChange{{"CONSTRAINT_FAILED:ele-1", "Observation.component[0].valueQuantity", 775}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[3].valueRange", 776}, {"CONSTRAINT_FAILED:ele-1", "Observation.component[4].valueQuantity", 777}},
			},
		}},
	{file: "in/contained", nature: "§9.4: choice dentro de un recurso contenido",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.contained[0].component[0]", "valuePeriod", "valueString", "18:19", 74}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.contained[0].component[0]", 74}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.contained[0].component[0]", "valuePeriod", "valueString", "18:19", 429}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.contained[0].component[0]", 429}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.contained[0].component[0]", "valuePeriod", "valueString", "18:19", 783}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.contained[0].component[0]", 783}},
			},
		}},
	{file: "in/extension-order", nature: "§11.2: Extension.value[x] valueCode/valueString en dos órdenes, y tres opciones",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Patient.extension[0]", "valueString", "valueCode", "4:48", 83}, {"Patient.extension[1]", "valueString", "valueCode", "5:64", 84}, {"Patient.extension[2]", "valueCode", "valueBoolean", "6:64", 86}, {"Patient.extension[2]", "valueString", "valueBoolean", "6:48", 85}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[0]", 83}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[1]", 84}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[2]", 86}},
			},
			"4.3.0": {
				disc: []csDisc{{"Patient.extension[0]", "valueString", "valueCode", "4:48", 438}, {"Patient.extension[1]", "valueString", "valueCode", "5:64", 439}, {"Patient.extension[2]", "valueCode", "valueBoolean", "6:64", 441}, {"Patient.extension[2]", "valueString", "valueBoolean", "6:48", 440}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[0]", 438}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[1]", 439}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[2]", 441}},
			},
			"5.0.0": {
				disc: []csDisc{{"Patient.extension[0]", "valueString", "valueCode", "4:48", 792}, {"Patient.extension[1]", "valueString", "valueCode", "5:64", 793}, {"Patient.extension[2]", "valueCode", "valueBoolean", "6:64", 795}, {"Patient.extension[2]", "valueString", "valueBoolean", "6:48", 794}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[0]", 792}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[1]", 793}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[2]", 795}},
			},
		}},
	{file: "in/given-multi-distinct", nature: "control de given-multi: claves distintas, HL7 da los dos",
		shadow: "given",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean", "19:23", 95}, {"Patient.name[0].given[1].extension[0].extension[0]", "valueInteger", "valueBoolean", "33:24", 96}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[0].extension[0].extension[0]", 95}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 96}},
			},
			"4.3.0": {
				disc: []csDisc{{"Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean", "19:23", 450}, {"Patient.name[0].given[1].extension[0].extension[0]", "valueInteger", "valueBoolean", "33:24", 451}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[0].extension[0].extension[0]", 450}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 451}},
			},
			"5.0.0": {
				disc: []csDisc{{"Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean", "19:23", 804}, {"Patient.name[0].given[1].extension[0].extension[0]", "valueInteger", "valueBoolean", "33:24", 805}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[0].extension[0].extension[0]", 804}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 805}},
			},
		}},
	{file: "in/given-multi", nature: "§10.2, §12: dos ítems _given pierden la misma clave; HL7 junta los dos issues en uno",
		shadow: "given",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean", "19:23", 103}, {"Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean", "33:23", 103}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[0].extension[0].extension[0]", 103}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 103}},
			},
			"4.3.0": {
				disc: []csDisc{{"Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean", "19:23", 458}, {"Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean", "33:23", 458}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[0].extension[0].extension[0]", 458}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 458}},
			},
			"5.0.0": {
				disc: []csDisc{{"Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean", "19:23", 812}, {"Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean", "33:23", 812}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[0].extension[0].extension[0]", 812}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 812}},
			},
		}},
	{file: "in/nested-choice", nature: "§9.4: choice interno bajo una rama ganadora (informa) y bajo una descartada (silencio)",
		rewrite: [2]string{"valueCodeableConcept", "value[x]"},
		exp: map[string]csExp{
			"4.0.1": {
				disc:     []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "28:17", 111}, {"Observation.component[0].valueCodeableConcept.coding[0].extension[0]", "valueString", "valueBoolean", "20:22", 110}, {"Observation.component[1]", "valueCodeableConcept", "valueQuantity", "37:26", 112}},
				gone:     []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 111}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0].valueCodeableConcept.coding[0].extension[0]", 110}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 112}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1].valueCodeableConcept.coding[0].extension[0]", 112}},
				goneWarn: []csChange{{"EXTENSION_UNKNOWN", "Observation.component[1].valueCodeableConcept.coding[0].extension[0]", 112}},
			},
			"4.3.0": {
				disc:     []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "28:17", 466}, {"Observation.component[0].valueCodeableConcept.coding[0].extension[0]", "valueString", "valueBoolean", "20:22", 465}, {"Observation.component[1]", "valueCodeableConcept", "valueQuantity", "37:26", 467}},
				gone:     []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 466}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0].valueCodeableConcept.coding[0].extension[0]", 465}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 467}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1].valueCodeableConcept.coding[0].extension[0]", 467}},
				goneWarn: []csChange{{"EXTENSION_UNKNOWN", "Observation.component[1].valueCodeableConcept.coding[0].extension[0]", 467}},
			},
			"5.0.0": {
				disc:     []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "28:17", 820}, {"Observation.component[0].valueCodeableConcept.coding[0].extension[0]", "valueString", "valueBoolean", "20:22", 819}, {"Observation.component[1]", "valueCodeableConcept", "valueQuantity", "37:26", 821}},
				gone:     []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 820}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0].valueCodeableConcept.coding[0].extension[0]", 819}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 821}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1].valueCodeableConcept.coding[0].extension[0]", 821}},
				goneWarn: []csChange{{"EXTENSION_UNKNOWN", "Observation.component[1].valueCodeableConcept.coding[0].extension[0]", 821}},
			},
		}},
	{file: "in/obs", nature: "§1: _valueQuantity no es variante, sombra sola, ganadora null/[]; el choice y la sombra de la perdedora se descartan por separado",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[1]", "valueBoolean", "valueString", "24:21", 123}, {"Observation.component[2]", "valueString", "valueQuantity", "33:20", 124}, {"Observation.component[2]", "_valueString", "valueQuantity", "34:21", 125}, {"Observation.component[3]", "valueBoolean", "valueString", "43:21", 127}, {"Observation.component[4]", "valueBoolean", "valueQuantity", "50:21", 129}, {"Observation.component[5]", "valuePeriod", "valueString", "57:20", 130}, {"Observation.component[6]", "valueBoolean", "valueString", "66:21", 132}, {"Observation.component[7]", "valueString", "valueQuantity", "76:20", 134}},
				unk:  []csUnk{{"Observation.component[0]", "_valueQuantity"}, {"Observation.component[7]", "_valueQuantity"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 123}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 124}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 130}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[7]", 134}, {"STRUCTURE_UNKNOWN_ELEMENT", "Observation.component[2]._valueString.x", 124}, {"STRUCTURE_VALUE_EXPECTED", "Observation.component[5].valuePeriod.start", 130}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[1]", "valueBoolean", "valueString", "24:21", 478}, {"Observation.component[2]", "valueString", "valueQuantity", "33:20", 479}, {"Observation.component[2]", "_valueString", "valueQuantity", "34:21", 480}, {"Observation.component[3]", "valueBoolean", "valueString", "43:21", 482}, {"Observation.component[4]", "valueBoolean", "valueQuantity", "50:21", 484}, {"Observation.component[5]", "valuePeriod", "valueString", "57:20", 485}, {"Observation.component[6]", "valueBoolean", "valueString", "66:21", 487}, {"Observation.component[7]", "valueString", "valueQuantity", "76:20", 489}},
				unk:  []csUnk{{"Observation.component[0]", "_valueQuantity"}, {"Observation.component[7]", "_valueQuantity"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 478}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 479}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 485}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[7]", 489}, {"STRUCTURE_UNKNOWN_ELEMENT", "Observation.component[2]._valueString.x", 479}, {"STRUCTURE_VALUE_EXPECTED", "Observation.component[5].valuePeriod.start", 485}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[1]", "valueBoolean", "valueString", "24:21", 832}, {"Observation.component[2]", "valueString", "valueQuantity", "33:20", 833}, {"Observation.component[2]", "_valueString", "valueQuantity", "34:21", 834}, {"Observation.component[3]", "valueBoolean", "valueString", "43:21", 836}, {"Observation.component[4]", "valueBoolean", "valueQuantity", "50:21", 838}, {"Observation.component[5]", "valuePeriod", "valueString", "57:20", 839}, {"Observation.component[6]", "valueBoolean", "valueString", "66:21", 841}, {"Observation.component[7]", "valueString", "valueQuantity", "76:20", 843}},
				unk:  []csUnk{{"Observation.component[0]", "_valueQuantity"}, {"Observation.component[7]", "_valueQuantity"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 832}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[2]", 833}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[5]", 839}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[7]", 843}, {"STRUCTURE_UNKNOWN_ELEMENT", "Observation.component[2]._valueString.x", 833}, {"STRUCTURE_VALUE_EXPECTED", "Observation.component[5].valuePeriod.start", 839}},
			},
		}},
	{file: "in/parameters-resources", nature: "control (§9.4): recursos y valores rotos en Parameters, sin opciones en competencia",
		exp: map[string]csExp{
			"4.0.1": {add: []csChange{{"CONSTRAINT_FAILED:ele-1", "Parameters.parameter[3].valueAddress", 150}}},
			"4.3.0": {add: []csChange{{"CONSTRAINT_FAILED:ele-1", "Parameters.parameter[3].valueAddress", 506}, {"CONSTRAINT_FAILED:ele-1", "Parameters.parameter[3].valueAddress", 507}}},
			"5.0.0": {add: []csChange{{"CONSTRAINT_FAILED:ele-1", "Parameters.parameter[3].valueAddress", 859}}},
		}},
	{file: "in/params-resource", nature: "§9.4: choice dentro de Parameters.parameter.resource",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Parameters.parameter[0].resource.component[0]", "valuePeriod", "valueString", "20:20", 153}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].resource.component[0]", 153}},
			},
			"4.3.0": {
				disc: []csDisc{{"Parameters.parameter[0].resource.component[0]", "valuePeriod", "valueString", "20:20", 510}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].resource.component[0]", 510}},
			},
			"5.0.0": {
				disc: []csDisc{{"Parameters.parameter[0].resource.component[0]", "valuePeriod", "valueString", "20:20", 862}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].resource.component[0]", 862}},
			},
		}},
	{file: "in/params", nature: "§1: CodeableReference/Reference en Parameters (R5 sí, R4 y R4B no) y objeto envuelto en un recurso",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Parameters.parameter[1].resource.component", "valuePeriod", "valueString", "28:24", 161}},
				unk:  []csUnk{{"Parameters.parameter[0]", "valueCodeableReference"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1].resource.component", 161}, {"STRUCTURE_VALUE_EXPECTED", "Parameters.parameter[1].resource.component.valuePeriod.start", 161}},
			},
			"4.3.0": {
				disc: []csDisc{{"Parameters.parameter[1].resource.component", "valuePeriod", "valueString", "28:24", 518}},
				unk:  []csUnk{{"Parameters.parameter[0]", "valueCodeableReference"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1].resource.component", 518}, {"STRUCTURE_VALUE_EXPECTED", "Parameters.parameter[1].resource.component.valuePeriod.start", 518}},
			},
			"5.0.0": {
				disc: []csDisc{{"Parameters.parameter[0]", "valueReference", "valueCodeableReference", "6:23", 868}, {"Parameters.parameter[1].resource.component", "valuePeriod", "valueString", "28:24", 870}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0]", 868}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1].resource.component", 870}, {"STRUCTURE_VALUE_EXPECTED", "Parameters.parameter[1].resource.component.valuePeriod.start", 870}},
			},
		}},
	{file: "in/refcr-ext", nature: "§9.1 c: Extension.value[x] Reference/CodeableReference en dos órdenes (R4: desconocida; R4B y R5: CodeableReference gana)",
		exp: map[string]csExp{
			"4.0.1": {
				unk: []csUnk{{"Patient.extension[0]", "valueCodeableReference"}, {"Patient.extension[1]", "valueCodeableReference"}},
			},
			"4.3.0": {
				disc: []csDisc{{"Patient.extension[0]", "valueReference", "valueCodeableReference", "7:20", 526}, {"Patient.extension[1]", "valueReference", "valueCodeableReference", "23:20", 527}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[0]", 526}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[1]", 527}},
			},
			"5.0.0": {
				disc: []csDisc{{"Patient.extension[0]", "valueReference", "valueCodeableReference", "7:20", 878}, {"Patient.extension[1]", "valueReference", "valueCodeableReference", "23:20", 879}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[0]", 878}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.extension[1]", 879}},
			},
		}},
	{file: "in/refcr-params", nature: "§9.1 c: Parameters.parameter.value[x] Reference/CodeableReference (R4 y R4B: desconocida; R5: CodeableReference gana)",
		exp: map[string]csExp{
			"4.0.1 4.3.0": {
				unk: []csUnk{{"Parameters.parameter[0]", "valueCodeableReference"}, {"Parameters.parameter[1]", "valueCodeableReference"}},
			},
			"5.0.0": {
				disc: []csDisc{{"Parameters.parameter[0]", "valueReference", "valueCodeableReference", "7:20", 886}, {"Parameters.parameter[1]", "valueReference", "valueCodeableReference", "23:20", 887}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0]", 886}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1]", 887}},
			},
		}},
	{file: "in/required-choice", nature: "§10: answerBoolean requerido mal formado (null, [], solo sombra, \"wrong\"); gana siempre y answerString se descarta",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "9:73", 181}, {"Questionnaire.item[1].enableWhen[1]", "answerString", "answerBoolean", "10:71", 183}, {"Questionnaire.item[1].enableWhen[2]", "answerString", "answerBoolean", "11:80", 184}, {"Questionnaire.item[1].enableWhen[3]", "answerString", "answerBoolean", "12:76", 186}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Questionnaire.item[1].enableWhen[2]", 184}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Questionnaire.item[1].enableWhen[3]", 186}},
				add:  []csChange{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]", 187}, {"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[1].answer[x]", 188}},
			},
			"4.3.0": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "9:73", 538}, {"Questionnaire.item[1].enableWhen[1]", "answerString", "answerBoolean", "10:71", 540}, {"Questionnaire.item[1].enableWhen[2]", "answerString", "answerBoolean", "11:80", 541}, {"Questionnaire.item[1].enableWhen[3]", "answerString", "answerBoolean", "12:76", 543}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Questionnaire.item[1].enableWhen[2]", 541}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Questionnaire.item[1].enableWhen[3]", 543}},
				add:  []csChange{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]", 544}, {"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[1].answer[x]", 545}},
			},
			"5.0.0": {
				disc: []csDisc{{"Questionnaire.item[1].enableWhen[0]", "answerString", "answerBoolean", "9:73", 890}, {"Questionnaire.item[1].enableWhen[1]", "answerString", "answerBoolean", "10:71", 892}, {"Questionnaire.item[1].enableWhen[2]", "answerString", "answerBoolean", "11:80", 893}, {"Questionnaire.item[1].enableWhen[3]", "answerString", "answerBoolean", "12:76", 895}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Questionnaire.item[1].enableWhen[2]", 893}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Questionnaire.item[1].enableWhen[3]", 895}},
				add:  []csChange{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]", 896}, {"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[1].answer[x]", 897}},
			},
		}},
	{file: "in/shadow-padding", nature: "§9.4: arreglos de valor y sombra de distinto largo, con relleno null; el índice escrito sigue al ítem de la sombra",
		shadow: "given",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Patient.name[0].given[1].extension[0]", "valueString", "valueBoolean", "18:21", 192}, {"Patient.name[1].given[1].extension[0]", "valueString", "valueBoolean", "35:21", 193}, {"Patient.name[2].given[0].extension[0]", "valueString", "valueBoolean", "52:21", 194}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0]", 192}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[1]._given[1].extension[0]", 193}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[2]._given[0].extension[0]", 194}},
			},
			"4.3.0": {
				disc: []csDisc{{"Patient.name[0].given[1].extension[0]", "valueString", "valueBoolean", "18:21", 550}, {"Patient.name[1].given[1].extension[0]", "valueString", "valueBoolean", "35:21", 551}, {"Patient.name[2].given[0].extension[0]", "valueString", "valueBoolean", "52:21", 552}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0]", 550}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[1]._given[1].extension[0]", 551}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[2]._given[0].extension[0]", 552}},
			},
			"5.0.0": {
				disc: []csDisc{{"Patient.name[0].given[1].extension[0]", "valueString", "valueBoolean", "18:21", 901}, {"Patient.name[1].given[1].extension[0]", "valueString", "valueBoolean", "35:21", 902}, {"Patient.name[2].given[0].extension[0]", "valueString", "valueBoolean", "52:21", 903}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0]", 901}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[1]._given[1].extension[0]", 902}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[2]._given[0].extension[0]", 903}},
			},
		}},
	{file: "in/shadow-winner", nature: "§5: ganadora solo con sombra (_valueString) y perdedora con valueBoolean y _valueBoolean",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "16:18", 202}, {"Observation.component[0]", "_valueBoolean", "valueString", "17:19", 203}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 202}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "16:18", 560}, {"Observation.component[0]", "_valueBoolean", "valueString", "17:19", 561}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 560}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "16:18", 911}, {"Observation.component[0]", "_valueBoolean", "valueString", "17:19", 912}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 911}},
			},
		}},
	{file: "in/split-lines", nature: "§10.1, §10.2: claves en líneas distintas del valor; valueString bajo given[1] y deceasedDateTime en Patient",
		shadow: "given",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean", "11:24", 210}, {"Patient", "deceasedDateTime", "deceasedBoolean", "18:21", 211}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient", 211}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 210}},
			},
			"4.3.0": {
				disc: []csDisc{{"Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean", "11:24", 569}, {"Patient", "deceasedDateTime", "deceasedBoolean", "18:21", 570}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient", 570}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 569}},
			},
			"5.0.0": {
				disc: []csDisc{{"Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean", "11:24", 919}, {"Patient", "deceasedDateTime", "deceasedBoolean", "18:21", 920}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient", 920}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Patient.name[0]._given[1].extension[0].extension[0]", 919}},
			},
		}},
	{file: "in/split-value", nature: "§10.1: valor partido en varias líneas (valuePeriod, valueBoolean)",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "13:19", 216}, {"Observation.component[0]", "valuePeriod", "valueString", "9:18", 215}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 216}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "13:19", 575}, {"Observation.component[0]", "valuePeriod", "valueString", "9:18", 574}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 575}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "13:19", 925}, {"Observation.component[0]", "valuePeriod", "valueString", "9:18", 924}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 925}},
			},
		}},
	{file: "in/three-variants", nature: "§5: tres opciones, gana valueString",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "16:18", 223}, {"Observation.component[0]", "valuePeriod", "valueString", "13:17", 222}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 223}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "16:18", 582}, {"Observation.component[0]", "valuePeriod", "valueString", "13:17", 581}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 582}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueBoolean", "valueString", "16:18", 932}, {"Observation.component[0]", "valuePeriod", "valueString", "13:17", 931}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 932}},
			},
		}},
	{file: "in/unknown-suffix", nature: "§5: valueFoo sigue siendo desconocida y no compite",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[1]", "valuePeriod", "valueString", "21:17", 231}},
				unk:  []csUnk{{"Observation.component[0]", "valueFoo"}, {"Observation.component[1]", "valueFoo"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 231}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[1]", "valuePeriod", "valueString", "21:17", 590}},
				unk:  []csUnk{{"Observation.component[0]", "valueFoo"}, {"Observation.component[1]", "valueFoo"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 590}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[1]", "valuePeriod", "valueString", "21:17", 940}},
				unk:  []csUnk{{"Observation.component[0]", "valueFoo"}, {"Observation.component[1]", "valueFoo"}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 940}},
			},
		}},
	{file: "in/wrapped", nature: "§5: componente envuelto (objeto donde va un arreglo): el descarte va en el padre escrito, sin índice",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component", "valuePeriod", "valueString", "13:16", 238}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component", 238}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component", "valuePeriod", "valueString", "13:16", 597}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component", 597}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component", "valuePeriod", "valueString", "13:16", 947}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component", 947}},
			},
		}},
	{file: "in-profiled/bind-loser", nature: "§9.3 binding requerido local, violación en la perdedora (valueString \"zzz\")",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 244}},
				gone: []csChange{{"BINDING_REQUIRED", "Observation.component[0].valueString", 244}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 244}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 603}},
				gone: []csChange{{"BINDING_REQUIRED", "Observation.component[0].valueString", 603}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 603}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 953}},
				gone: []csChange{{"BINDING_REQUIRED", "Observation.component[0].valueString", 953}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 953}},
			},
		}},
	{file: "in-profiled/bind-winner", nature: "§9.3 binding requerido local, violación en la ganadora (valueCodeableConcept zzz)",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 250}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 250}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 609}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 609}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 959}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 959}},
			},
		}},
	{file: "in-profiled/forbid-winner", nature: "§9.1 perfil que prohíbe a la ganadora de la base (solo Period): gana valueString y después el error de tipo",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 258}, {"Observation.component[1]", "valuePeriod", "valueString", "27:17", 259}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 258}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 259}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 617}, {"Observation.component[1]", "valuePeriod", "valueString", "27:17", 618}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 617}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 618}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 967}, {"Observation.component[1]", "valuePeriod", "valueString", "27:17", 968}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 967}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 968}},
			},
		}},
	{file: "in-profiled/inv-loser", nature: "§9.3 invariante FHIRPath (cv-1) con la violación en la perdedora",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "21:17", 267}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 267}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "21:17", 626}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 626}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "21:17", 976}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 976}},
			},
		}},
	{file: "in-profiled/inv-winner", nature: "§9.3 invariante FHIRPath (cv-1) con la violación en la ganadora",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 273}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 273}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 632}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 632}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 982}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 982}},
			},
		}},
	{file: "in-profiled/pattern-loser", nature: "§9.3 pattern de CodeableConcept, violación en la perdedora (valueString)",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 280}},
				gone: []csChange{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString", 280}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 280}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 639}},
				gone: []csChange{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString", 639}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 639}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 989}},
				gone: []csChange{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString", 989}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 989}},
			},
		}},
	{file: "in-profiled/pattern-winner", nature: "§9.3 pattern de CodeableConcept, violación en la ganadora",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 286}},
				gone: []csChange{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString", 286}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 286}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 645}},
				gone: []csChange{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString", 645}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 645}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueCodeableConcept", "26:17", 995}},
				gone: []csChange{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString", 995}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 995}},
			},
		}},
	{file: "in-profiled/pcard-loser", nature: "§9.3 cardinalidad con perfil (min 1), violación en la perdedora (valuePeriod: null)",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 293}},
				gone: []csChange{{"STRUCTURE_OBJECT_EXPECTED", "Observation.component[0].valuePeriod", 293}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 652}},
				gone: []csChange{{"STRUCTURE_OBJECT_EXPECTED", "Observation.component[0].valuePeriod", 652}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 1002}},
				gone: []csChange{{"STRUCTURE_OBJECT_EXPECTED", "Observation.component[0].valuePeriod", 1002}},
			},
		}},
	{file: "in-profiled/pcard-winner", nature: "§9.3 cardinalidad con perfil (min 1), violación en la ganadora (valueString: null)",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 300}},
				add:  []csChange{{"CARDINALITY_MIN", "Observation.component[0].value[x]", 305}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 659}},
				add:  []csChange{{"CARDINALITY_MIN", "Observation.component[0].value[x]", 664}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 1009}},
				add:  []csChange{{"CARDINALITY_MIN", "Observation.component[0].value[x]", 1014}},
			},
		}},
	{file: "in-profiled/profile", nature: "§1: p-code sobre un valueString descartado (solo el descarte); par[2] gana valueBoolean y el perfil lo rechaza",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Parameters.parameter[0]", "valueString", "valueCode", "11:20", 307}, {"Parameters.parameter[1]", "valueString", "valueCode", "17:20", 308}, {"Parameters.parameter[2]", "valueString", "valueBoolean", "21:20", 309}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0]", 307}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1]", 308}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[2]", 309}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[0].valueString", 307}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[1].valueString", 308}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[2].valueString", 309}},
			},
			"4.3.0": {
				disc: []csDisc{{"Parameters.parameter[0]", "valueString", "valueCode", "11:20", 666}, {"Parameters.parameter[1]", "valueString", "valueCode", "17:20", 667}, {"Parameters.parameter[2]", "valueString", "valueBoolean", "21:20", 668}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0]", 666}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1]", 667}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[2]", 668}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[0].valueString", 666}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[1].valueString", 667}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[2].valueString", 668}},
			},
			"5.0.0": {
				disc: []csDisc{{"Parameters.parameter[0]", "valueString", "valueCode", "11:20", 1016}, {"Parameters.parameter[1]", "valueString", "valueCode", "17:20", 1017}, {"Parameters.parameter[2]", "valueString", "valueBoolean", "21:20", 1018}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0]", 1016}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[1]", 1017}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[2]", 1018}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[0].valueString", 1016}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[1].valueString", 1017}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Parameters.parameter[2].valueString", 1018}},
			},
		}},
	{file: "in-profiled/reorder", nature: "§9.1 perfil que reordena los tipos (Period, string): gana igual valueString, el de la base",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 312}, {"Observation.component[1]", "valuePeriod", "valueString", "27:17", 313}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 312}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 313}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 671}, {"Observation.component[1]", "valuePeriod", "valueString", "27:17", 672}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 671}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 672}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 1021}, {"Observation.component[1]", "valuePeriod", "valueString", "27:17", 1022}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 1021}, {"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[1]", 1022}},
			},
		}},
	{file: "in-profiled/slice-loser", nature: "§9.3 slicing cerrado por tipo, violación en la perdedora",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 319}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 319}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valuePeriod", 319}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 678}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 678}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valuePeriod", 678}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valuePeriod", "valueString", "19:17", 1028}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 1028}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valuePeriod", 1028}},
			},
		}},
	{file: "in-profiled/slice-winner", nature: "§9.3 slicing cerrado por tipo, violación en la ganadora",
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "21:17", 325}},
				// main emparejaba el slice cerrado por la perdedora valueString y daba el error de tipo de la ganadora; sin ella,
				// la ganadora no calza en ningún slice, como en HL7 (Validation_VAL_Profile_NotSlice)
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 325}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valueQuantity", 325}},
				add:  []csChange{{"SLICING_NO_MATCH", "Observation.component[0]", 330}},
			},
			"4.3.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "21:17", 684}},
				// main emparejaba el slice cerrado por la perdedora valueString y daba el error de tipo de la ganadora; sin ella,
				// la ganadora no calza en ningún slice, como en HL7 (Validation_VAL_Profile_NotSlice)
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 684}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valueQuantity", 684}},
				add:  []csChange{{"SLICING_NO_MATCH", "Observation.component[0]", 689}},
			},
			"5.0.0": {
				disc: []csDisc{{"Observation.component[0]", "valueString", "valueQuantity", "21:17", 1034}},
				// main emparejaba el slice cerrado por la perdedora valueString y daba el error de tipo de la ganadora; sin ella,
				// la ganadora no calza en ningún slice, como en HL7 (Validation_VAL_Profile_NotSlice)
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Observation.component[0]", 1034}, {"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valueQuantity", 1034}},
				add:  []csChange{{"SLICING_NO_MATCH", "Observation.component[0]", 1039}},
			},
		}},
	{file: "in-profiled/t21", nature: "§11.3: perfil de tipo de datos (t-t21, bounds solo Period): HL7 7.0.8 conserva boundsDuration y descarta boundsPeriod",
		rewrite: [2]string{"valueTiming", "value[x]"},
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Parameters.parameter[0].valueTiming.repeat", "boundsPeriod", "boundsDuration", "14:20", 332}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].valueTiming.repeat", 332}},
			},
			"4.3.0": {
				disc: []csDisc{{"Parameters.parameter[0].valueTiming.repeat", "boundsPeriod", "boundsDuration", "14:20", 691}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].valueTiming.repeat", 691}},
			},
			"5.0.0": {
				disc: []csDisc{{"Parameters.parameter[0].valueTiming.repeat", "boundsPeriod", "boundsDuration", "14:20", 1041}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].valueTiming.repeat", 1041}},
			},
		}},
	{file: "in-profiled/t21one", nature: "§11.3 control: solo boundsDuration, sin descarte; mismo error de tipo",
		exp: map[string]csExp{
			"4.0.1 4.3.0 5.0.0": {},
		}},
	{file: "in-profiled/t21rev", nature: "§11.3: t21 con las claves en el otro orden del JSON",
		rewrite: [2]string{"valueTiming", "value[x]"},
		exp: map[string]csExp{
			"4.0.1": {
				disc: []csDisc{{"Parameters.parameter[0].valueTiming.repeat", "boundsPeriod", "boundsDuration", "1:290", 345}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].valueTiming.repeat", 345}},
			},
			"4.3.0": {
				disc: []csDisc{{"Parameters.parameter[0].valueTiming.repeat", "boundsPeriod", "boundsDuration", "1:290", 704}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].valueTiming.repeat", 704}},
			},
			"5.0.0": {
				disc: []csDisc{{"Parameters.parameter[0].valueTiming.repeat", "boundsPeriod", "boundsDuration", "1:290", 1054}},
				gone: []csChange{{"STRUCTURE_CHOICE_MUTUAL_EXCLUSION", "Parameters.parameter[0].valueTiming.repeat", 1054}},
			},
		}},
}
