package state

// Contains all values in a hirachichal order from the OPC UA server
type ServerState struct {
	A Aggregat
	C Compressor
	K Kondensator
	R Raum
}

type Aggregat struct {
	Al  Aggregat_Alarm
	BD  Aggregat_Betriebsdaten
	Out Aggregat_Out
	P   Aggregat_Parameter
}

type Compressor struct {
	Al  Compressor_Alarm
	BD  Compressor_Betriebsdaten
	Out Compressor_Out
	P   Compressor_Parameter
	Z   Compressor_Zaehler
}

type Kondensator struct {
	Al  Kondensator_Alarm
	Out Kondensator_Out
	Z   Kondensator_Zaehler
}

type Raum struct {
	Al  Raum_Alarm
	BD  Raum_Betriebsdaten
	In  Raum_Input
	Out Raum_Output
	P   Raum_Parameter
	Z   Raum_Zaehler
}

type Aggregat_Alarm struct {
	ADruckPCO      bool `json:"A.ADruckPCO"`
	AFlussigSchlag bool `json:"A.AFlussigSchlag"`
	AKWSGasalarm   bool `json:"A.AKWSGasalarm"`
	AlHD           bool `json:"A.AlHD"`
	AlND           bool `json:"A.AlND"`
	APhasenrelais  bool `json:"A.APhasenrelais"`
	AVorlauftemp   bool `json:"A.AVorlauftemp"`
	NDAbschalt     bool `json:"A.NDAbschalt"`
	PuDoZeit       bool `json:"A.PuDoZeit"`
	WDetektKalt    bool `json:"A.WDetektKalt"`
	WFlussigSchlag bool `json:"A.WFlussigSchlag"`
	WKaltSchwimm   bool `json:"A.WKaltSchwimm"`
	WKWSBetrieb    bool `json:"A.WKWSBetrieb"`
	WKWSDiffDruck  bool `json:"A.WKWSDiffDruck"`
	WKWSPumpeA     bool `json:"A.WKWSPumpeA"`
	WKWSPumpeB     bool `json:"A.WKWSPumpeB"`
	WKWSSammel     bool `json:"A.WKWSSammel"`
	WLeerTakte     bool `json:"A.WLeerTakte"`
	WVerdichtEnd   bool `json:"A.WVerdichtEnd"`
	WVerflMotor    bool `json:"A.WVerflMotor"`
	WVerfUDruck    bool `json:"A.WVerfUDruck"`
}

type Aggregat_Betriebsdaten struct {
	AggAngefordert        string `json:"A.BD.AggAngefordert"`
	AggLeistungAktiv      string `json:"A.BD.AggLeistAktiv"`
	AggLeistungSoll       string `json:"A.BD.AggLeistungSoll"`
	AggLeistungVerfuegbar string `json:"A.BD.AggLeistVerfüg"`
	AggMaxAuslastung      string `json:"A.BD.AggMaxAuslasung"`
	AggNachkuhl           string `json:"A.BD.AggNachkuhl"`
	AggUeberlastSchwIst   string `json:"A.BD.AggUeberlastSchwIst"`
	AlAggLastAbsch        string `json:"A.BD.AlAggLastAbsch"`
	AlAggLastMOP          string `json:"A.BD.AlAggLastMOP"`
	AlDruckHD             string `json:"A.BD.AlDruckHD"`
	AlDruckND             string `json:"A.BD.AlDruckND"`
	AlDruckPCO            string `json:"A.BD.AlDruckPCO"`
	AlKaelteDetek         string `json:"A.BD.AlKaelteDetek"`
	AlKaltSchwimm         string `json:"A.BD.AlKaltSchwimm"`
	AlKWSGasalarm         string `json:"A.BD.AlKWS_Gasalarm"`
	AlKWS_PumpA           string `json:"A.BD.AlKWS_PumpA"`
	AlKWS_PumpB           string `json:"A.BD.AlKWS_PumpB"`
	ALKWS_SammelStoer     string `json:"A.BD.ALKWS_SammelStoer"`
	ALPhasenrelais        string `json:"A.BD.ALPhasenrelais"`
	AlVerflMotor          string `json:"A.BD.AlVerflMotor"`
	AnsaugTemp            string `json:"A.BD.AnsaugTemp"`
	DruckPIDlimitAkt      string `json:"A.BD.DruckPIDlimitAkt"`
	DruckPIDoverflow      string `json:"A.BD.DruckPIDoverflow"`
	Energie               string `json:"A.BD.Energie"`
	FluessigTemp          string `json:"A.BD.FluessigTemp"`
	KWSFreigabe           string `json:"A.BD.KWS_Freigabe"`
	KWSMischerPos         string `json:"A.BD.KWS_MischerPos"`
	KWSSpeicherSoll       string `json:"A.BD.KWS_SpeicherSoll"`
	KWSSpeicherSollVolt   string `json:"A.BD.KWS_SpeicherSollVolt"`
	MOPHD                 string `json:"A.BD.MOPHD"`
	MOPND                 string `json:"A.BD.MOPND"`
	Raum10Kuhl            string `json:"A.BD.Raum10Kuhl"`
	Raum11Kuhl            string `json:"A.BD.Raum11Kuhl"`
	Raum12Kuhl            string `json:"A.BD.Raum12Kuhl"`
	Raum1Kuhl             string `json:"A.BD.Raum1Kuhl"`
	Raum2Kuhl             string `json:"A.BD.Raum2Kuhl"`
	Raum3Kuhl             string `json:"A.BD.Raum3Kuhl"`
	Raum4Kuhl             string `json:"A.BD.Raum4Kuhl"`
	Raum5Kuhl             string `json:"A.BD.Raum5Kuhl"`
	Raum6Kuhl             string `json:"A.BD.Raum6Kuhl"`
	Raum7Kuhl             string `json:"A.BD.Raum7Kuhl"`
	Raum8Kuhl             string `json:"A.BD.Raum8Kuhl"`
	Raum9Kuhl             string `json:"A.BD.Raum9Kuhl"`
	RaumAktKuhl           string `json:"A.BD.RaumAktKuhl"`
	ReglerModusHD         string `json:"A.BD.ReglerModusHD"`
	ReglerModusND         string `json:"A.BD.ReglerModusND"`
	SaugDruck             string `json:"A.BD.SaugDruck"`
	SaugDruckSoll         string `json:"A.BD.SaugDruckSoll"`
	SaugPIDlimitAkt       string `json:"A.BD.SaugPIDlimitAkt"`
	SaugPIDoverflow       string `json:"A.BD.SaugPIDoverflow"`
	SaugTemp              string `json:"A.BD.SaugTemp"`
	TempDiff              string `json:"A.BD.TempDiff"`
	Überhitzung           string `json:"A.BD.Überhitzung"`
	VerdaTemp             string `json:"A.BD.VerdaTemp"`
	VerdaTempSoll         string `json:"A.BD.VerdaTempSoll"`
	VerdiEndTemp          string `json:"A.BD.VerdiEndTemp"`
	VerdStellwert         string `json:"A.BD.VerdStellwert"`
	VerfDruck             string `json:"A.BD.VerfDruck"`
	VerfDruckSoll         string `json:"A.BD.VerfDruckSoll"`
	VerfLeist             string `json:"A.BD.VerfLeist"`
	VerfStellwert         string `json:"A.BD.VerfStellwert"`
	VerfTemp              string `json:"A.BD.VerfTemp"`
	ZuVerzRaumAktiv       string `json:"A.BD.ZuVerzRaumAktiv"`
}

type Aggregat_Out struct {
	BypassVerf   string `json:"A.Out.BypassVerf"`
	EnthitzDigi  string `json:"A.Out.EnthitzDigi"`
	EnthitzStell string `json:"A.Out.EnthitzStell"`
	FUVerdDreh   string `json:"A.Out.FUVerdDreh"`
	FUVerdDreh2  string `json:"A.Out.FUVerdDreh2"`
	KWS_Freigabe string `json:"A.Out.KWS_Freigabe"`
	KWS_Mischer  string `json:"A.Out.KWS_Mischer"`
	KWS_Pumpe    string `json:"A.Out.KWS_Pumpe"`
	NDBruecke    string `json:"A.Out.NDBruecke"`
	ResetAgg     string `json:"A.Out.ResetAgg"`
	VerflStell   string `json:"A.Out.VerflStell"`
	VHGA         string `json:"A.Out.VHGA"`
}

type Aggregat_Parameter struct {
	AbglFluess           string `json:"A.P.AbglFluess"`
	AbglVerdiEnd         string `json:"A.P.AbglVerdiEnd"`
	AlFluessSchlag       string `json:"A.P.AlFluessSchlag"`
	AlKMnachAgg          string `json:"A.P.AlKMnachAgg"`
	AlPuDoTakt           string `json:"A.P.AlPuDoTakt"`
	AlVerzGasAlarm       string `json:"A.P.AlVerzGasAlarm"`
	AlVerzHitze          string `json:"A.P.AlVerzHitze"`
	AlVerzKWS_Sammel     string `json:"A.P.AlVerzKWS_Sammel"`
	AlVerzOelDruck       string `json:"A.P.AlVerzOelDruck"`
	AlVerzPumpe          string `json:"A.P.AlVerzPumpe"`
	AnsaugTemp           string `json:"A.P.AnsaugTemp"`
	DeltaTSaug           string `json:"A.P.DeltaTSaug"`
	DeltaTVerf           string `json:"A.P.DeltaTVerf"`
	DiffNachKuehl        string `json:"A.P.DiffNachKuehl"`
	EingabeHDC           string `json:"A.P.EingabeHDC"`
	EingabeNDC           string `json:"A.P.EingabeNDC"`
	EinzRaumKuehl        string `json:"A.P.EinzRaumKuehl"`
	FakAbtau             string `json:"A.P.FakAbtau"`
	FastOpenGrad         string `json:"A.P.FastOpenGrad"`
	FastOpenTime         string `json:"A.P.FastOpenTime"`
	FreigabeRegelung     string `json:"A.P.FreigabeRegelung"`
	HDSchwOben1B         string `json:"A.P.HDSchwOben1B"`
	HDSchwOben1C         string `json:"A.P.HDSchwOben1C"`
	HDSchwOben2B         string `json:"A.P.HDSchwOben2B"`
	HDSchwOben2C         string `json:"A.P.HDSchwOben2C"`
	HDSchwUnten1B        string `json:"A.P.HDSchwUnten1B"`
	HDSchwUnten1C        string `json:"A.P.HDSchwUnten1C"`
	HDSchwUnten2B        string `json:"A.P.HDSchwUnten2B"`
	HDSchwUnten2C        string `json:"A.P.HDSchwUnten2C"`
	HDUberdruck          string `json:"A.P.HDUberdruck"`
	IndexRaumVor         string `json:"A.P.IndexRaumVor"`
	KondDruckSchw1       string `json:"A.P.KondDruckSchw1"`
	KondDruckSchw2       string `json:"A.P.KondDruckSchw2"`
	KWS_Absenkung        string `json:"A.P.KWS_Absenkung"`
	KWSAlVerzDiffdruck   string `json:"A.P.KWSAlVerzDiffdruck"`
	KWSAuswahlReglerTemp string `json:"A.P.KWSAuswahlReglerTemp"`
	KWSDiffdruck         string `json:"A.P.KWSDiffdruck"`
	KWSminFreigZeit      string `json:"A.P.KWSminFreigZeit"`
	KWSMischerVerz       string `json:"A.P.KWSMischerVerz"`
	KWS_PCMabsenk        string `json:"A.P.KWS_PCMabsenk"`
	KWS_PCMabsenkHand    string `json:"A.P.KWS_PCMabsenkHand"`
	KWS_PCMsoll          string `json:"A.P.KWS_PCMsoll"`
	MaxVerdampf          string `json:"A.P.MaxVerdampf"`
	MaxZeitPuDo          string `json:"A.P.MaxZeitPuDo"`
	MinAnzRaumKuehl      string `json:"A.P.MinAnzRaumKuehl"`
	MinVerdampf          string `json:"A.P.MinVerdampf"`
	MinZeitStill         string `json:"A.P.MinZeitStill"`
	MischerHand          string `json:"A.P.MischerHand"`
	MischerHandPos       string `json:"A.P.MischerHandPos"`
	MischerKP            string `json:"A.P.MischerKP"`
	MischerSoll          string `json:"A.P.MischerSoll"`
	MischerTN            string `json:"A.P.MischerTN"`
	MischerTV            string `json:"A.P.MischerTV"`
	MischerWirksinn      string `json:"A.P.MischerWirksinn"`
	ModVerdichter        string `json:"A.P.ModVerdichter"`
	ModVerf              string `json:"A.P.ModVerf"`
	ModVerfNVerd         string `json:"A.P.ModVerfNVerd"`
	MOP_HD_Temp          string `json:"A.P.MOP_HD_Temp"`
	MOP_ND_Temp          string `json:"A.P.MOP_ND_Temp"`
	NachKuehl            string `json:"A.P.NachKuehl"`
	NDSchweOben1B        string `json:"A.P.NDSchweOben1B"`
	NDSchweOben1C        string `json:"A.P.NDSchweOben1C"`
	NDSchweOben2B        string `json:"A.P.NDSchweOben2B"`
	NDSchweOben2C        string `json:"A.P.NDSchweOben2C"`
	NDSchweUnten1B       string `json:"A.P.NDSchweUnten1B"`
	NDSchweUnten1C       string `json:"A.P.NDSchweUnten1C"`
	NDSchweUnten2B       string `json:"A.P.NDSchweUnten2B"`
	NDSchweUnten2C       string `json:"A.P.NDSchweUnten2C"`
	PCMSoll_0V           string `json:"A.P.PCMSoll_0V"`
	PCMSoll_10V          string `json:"A.P.PCMSoll_10V"`
	PID_ND_Totzone       string `json:"A.P.PID_ND_Totzone"`
	PrioGrenz            string `json:"A.P.PrioGrenz"`
	PuDoSchwelle         string `json:"A.P.PuDoSchwelle"`
	PuDoStell            string `json:"A.P.PuDoStell"`
	SammelVordruck       string `json:"A.P.SammelVordruck"`
	SaugTemp             string `json:"A.P.SaugTemp"`
	SaugVersch           string `json:"A.P.SaugVersch"`
	SchaltGesch          string `json:"A.P.SchaltGesch"`
	SchwelleSaug         string `json:"A.P.SchwelleSaug"`
	SollKondDruck        string `json:"A.P.SollKondDruck"`
	SollSaugDruck        string `json:"A.P.SollSaugDruck"`
	SollVerfMin          string `json:"A.P.SollVerfMin"`
	SollVerkMax_arw      string `json:"A.P.SollVerkMax_arw"`
	StartOpenGrad        string `json:"A.P.StartOpenGrad"`
	StartOpenZeit        string `json:"A.P.StartOpenZeit"`
	UberlastAgg          string `json:"A.P.UberlastAgg"`
	VerdAnlauf           string `json:"A.P.VerdAnlauf"`
	VerdichtEndTemp      string `json:"A.P.VerdichtEndTemp"`
	VerdichtEndZeit      string `json:"A.P.VerdichtEndZeit"`
	VerdVerz             string `json:"A.P.VerdVerz"`
	VerfVersch           string `json:"A.P.VerfVersch"`
	VerzKaltMittel       string `json:"A.P.VerzKaltMittel"`
	VorlaufAlHigh        string `json:"A.P.VorlaufAlHigh"`
	VorlaufAlLow         string `json:"A.P.VorlaufAlLow"`
	VorlaufAlVerz        string `json:"A.P.VorlaufAlVerz"`
	WarFluessSchlag      string `json:"A.P.WarFluessSchlag"`
	WarVerzHitze         string `json:"A.P.WarVerzHitze"`
	WattBetrag           string `json:"A.P.WattBetrag"`
	WinBypassZeit        string `json:"A.P.WinBypassZeit"`
	ZeitFastEin          string `json:"A.P.ZeitFastEin"`
	ZeitFastRueck        string `json:"A.P.ZeitFastRueck"`
	ZeitNorEin           string `json:"A.P.ZeitNorEin"`
	ZeitNorRueck         string `json:"A.P.ZeitNorRueck"`
	ZeitVerrND           string `json:"A.P.ZeitVerrND"`
}

type Compressor_Alarm struct {
	AlarmAFUstoer  string `json:"C.Al.AFUstoer"`
	AlarmAHDsicher string `json:"C.Al.AHDsicher"`
	AlarmAMotor    string `json:"C.Al.AMotor"`
	AlarmAOelGuard string `json:"C.Al.AOelGuard"`
	AlarmAOellevel string `json:"C.Al.AOellevel"`
	AlarmAOlDruck  string `json:"C.Al.AOlDruck"`
}

type Compressor_Betriebsdaten struct {
	AlFu             string `json:"C.BD.AlFU"`
	AlMotor          string `json:"C.BD.AlMotor"`
	AlOelLevel       string `json:"C.BD.AlOelLevel"`
	AlOlDruck        string `json:"C.BD.AlOlDruck"`
	AlSicherHD       string `json:"C.BD.AlSicherHD"`
	AnlaufEnt        string `json:"C.BD.AnlaufEnt"`
	Comp_HandAuto    string `json:"C.BD.Comp_HandAuto"`
	Gesperrt         string `json:"C.BD.Gesperrt"`
	LastAbschaltInt  string `json:"C.BD.LastAbschaltInt"`
	VerdV1           string `json:"C.BD.VerdV1"`
	VerdV2           string `json:"C.BD.VerdV2"`
	VerdV3           string `json:"C.BD.VerdV3"`
	VerzEinVerdCount string `json:"C.BD.VerzEinVerdCount"`
}

type Compressor_Out struct {
	AnlaufEnt      string `json:"C.Out.AnlaufEnt"`
	OelLevelVentil string `json:"C.Out.OelLevelVentil"`
	Verd           string `json:"C.Out.Verd"`
	VerdV1         string `json:"C.Out.VerdV1"`
	VerdV2         string `json:"C.Out.VerdV2"`
	VerdV3         string `json:"C.Out.VerdV3"`
}

type Compressor_Parameter struct {
	OelLevelFuellPause string `json:"C.P.OelLevFuellPause"`
	OelLevelFuellZeit  string `json:"C.P.OelLevFuellZeit"`
	OelLevelVersuche   string `json:"C.P.OelLevVersuche"`
}

type Compressor_Zaehler struct {
	BetrVerdAn    string `json:"C.Z.BetrVerdAn"`
	BetrVerdAnAkt string `json:"C.Z.BetrVerdAnAkt"`
	BetrVerdV1    string `json:"C.Z.BetrVerdV1"`
	BetrVerdV1Akt string `json:"C.Z.BetrVerdV1Akt"`
	BetrVerdV2    string `json:"C.Z.BetrVerdV2"`
	BetrVerdV2Akt string `json:"C.Z.BetrVerdV2Akt"`
	BetrVerdV3    string `json:"C.Z.BetrVerdV3"`
	BetrVerdV3Akt string `json:"C.Z.BetrVerdV3Akt"`
	OelLevelVsek  string `json:"C.Z.OelLevelVsek"`
	OelLevelVtkt  string `json:"C.Z.OelLevelVtkt"`
	SaiVerdAn     string `json:"C.Z.SaiVerdAn"`
	SaiVerdV1     string `json:"C.Z.SaiVerdV1"`
	SaiVerdV2     string `json:"C.Z.SaiVerdV2"`
	SaiVerdV3     string `json:"C.Z.SaiVerdV3"`
	VerdStart     string `json:"C.Z.VerdStart"`
}

type Kondensator_Alarm struct {
	AKondMot string `json:"K.Al.AKondMot"`
}

type Kondensator_Out struct {
	KondFreig string `json:"K.Out.KondFreig"`
	KondStell string `json:"K.Out.KondStell"`
}

type Kondensator_Zaehler struct {
	BetrKondLft string `json:"K.Z.BetrKondLft"`
	SaiKondLft  string `json:"K.Z.SaiKondLft"`
}

type Messkreis struct {
}

type Messkreis_Alarm struct {
	A string `json:"M.Al.AO2mess"`
	W string `json:"M.Al.WSrubSammel"`
}

type Messkreis_Betriebsdaten struct {
	AlCO2                    string `json:"M.BD.AlCO2" `
	ALDurchflSchlt           string `json:"M.BD.ALDurchflSchlt"`
	CO2ist                   string `json:"M.BD.CO2ist"`
	MessungCountCown         string `json:"M.BD.MessungCountCown"`
	MessungCountDownSichtbar string `json:"M.BD.MessungCountDownSichtbar"`
	N2FernHand               string `json:"M.BD.N2FernHand"`
	O2ist                    string `json:"M.BD.O2ist"`
	RaumNrInMess             string `json:"M.BD.RaumNrInMess"`
	ScrubLungCO2ist          string `json:"M.BD.ScrubLungCO2ist"`
	ScrubLungO2ist           string `json:"M.BD.ScrubLungO2ist"`
}

type Messkreis_Input struct {
	CO2Mess string `json:"M.In.CO2Mess"`
	O2Mess  string `json:"M.In.O2Mess"`
}

type Messkreis_Output struct {
	MessPump      string `json:"M.Out.MessPump"`
	MessVLuft     string `json:"M.Out.MessVLuft"`
	MessVMraum    string `json:"M.Out.MessVMraum"`
	MessVPruf     string `json:"M.Out.MessVPruf"`
	MessVScrLunge string `json:"M.Out.MessVScrLunge"`
	N2Fernsteuer  string `json:"M.Out.N2Fernsteuer"`
}

type Messkreis_Parameter struct {
	DiffDruckAktix  string `json:"M.P.DiffDruckAktix"`
	DurchflussAktix string `json:"M.P.DurchflussAktix"`
	KaliAktiv       string `json:"M.P.KaliAktiv"`
	KaliAuss        string `json:"M.P.KaliAuss"`
	KaliAussCO2     string `json:"M.P.KaliAussCO2"`
	KaliPruef       string `json:"M.P.KaliPruef"`
	KaliPruefCO2    string `json:"M.P.KaliPruefCO2"`
	KorrAuss        string `json:"M.P.KorrAuss"`
	KorrAussCO2     string `json:"M.P.KorrAussCO2"`
	KorrNull        string `json:"M.P.KorrNull"`
	KorrNullCO2     string `json:"M.P.KorrNullCO2"`
	KorrPruef       string `json:"M.P.KorrPruef"`
	KorrPruefCO2    string `json:"M.P.KorrPruefCO2"`
	Messzeit        string `json:"M.P.Messzeit"`
	MesszeitStart   string `json:"M.P.MesszeitStart"`
	N2EinzelRegelx  string `json:"M.P.N2EinzelRegelx"`
	N2FernFktEnable string `json:"M.P.N2FernFktEnable"`
	N2FernHand      string `json:"M.P.N2FernHand"`
	N2FernO2Soll    string `json:"M.P.N2FernO2Soll"`
	N2FernRaumNr    string `json:"M.P.N2FernRaumNr"`
	N2RegelAktiv    string `json:"M.P.N2RegelAktiv"`
	N2Vorrang       string `json:"M.P.N2Vorrang"`
	O2DefektOben    string `json:"M.P.O2DefektOben"`
	O2DefektUnten   string `json:"M.P.O2DefektUnten"`
	O2LuefterSperr  string `json:"M.P.O2LuefterSperr"`
	RaumManu        string `json:"M.P.RaumManu"`
	ScrubberAktiv   string `json:"M.P.ScrubberAktiv"`
}

type Raum_Alarm struct {
	AEEv         string `json:"R.Al.AEEv"`
	AFrost       string `json:"R.Al.AFrost"`
	AO2Low       string `json:"R.Al.AO2Low"`
	AZuKalt      string `json:"R.Al.AZuKalt"`
	WBedarfAbtau string `json:"R.Al.WBedarfAbtau"`
	WCO2Schwell  string `json:"R.Al.WCO2Schwell"`
	WFrost       string `json:"R.Al.WFrost"`
	WKaeltmittel string `json:"R.Al.WKaeltmittel"`
	WMessgasPump string `json:"R.Al.WMessgasPump"`
	WMotorVerda  string `json:"R.Al.WMotorVerda"`
	WTauwasser   string `json:"R.Al.WTauwasser"`
	WVerdaEis    string `json:"R.Al.WVerdaEis"`
	WZuWarm      string `json:"R.Al.WZuWarm"`
}

type Raum_Betriebsdaten struct {
	AbtauAnf           string `json:"R.BD.AbtauAnf"`
	AlEVentil          string `json:"R.BD.AlEVentil"`
	AlFrost            string `json:"R.BD.AlFrost"`
	CO2hand            string `json:"R.BD.CO2hand"`
	CO2ist             string `json:"R.BD.CO2ist"`
	KaltVSperrInt      string `json:"R.BD.KaltVSperrInt"`
	KVLastSperre       string `json:"R.BD.KVLastSperre"`
	LMsperr            string `json:"R.BD.LMsperr"`
	Luftfeu            string `json:"R.BD.Luftfeu"`
	O2ist              string `json:"R.BD.O2ist"`
	RaumDruck          string `json:"R.BD.RaumDruck"`
	RaumLeistAdaptiert string `json:"R.BD.RaumLeistAdaptiert"`
	SchnellKuehlCntDwn string `json:"R.BD.SchnellKuehlCntDwn"`
	SollTempEff        string `json:"R.BD.SollTempEff"`
	TauMax             string `json:"R.BD.TauMax"`
	Temp               string `json:"R.BD.Temp"`
	TempAbsenkAkt      string `json:"R.BD.TempAbsenkAkt"`
	TempAux1           string `json:"R.BD.TempAux1"`
	TempAux2           string `json:"R.BD.TempAux2"`
	TempAux3           string `json:"R.BD.TempAux3"`
	TempKontroll       string `json:"R.BD.TempKontroll"`
	Tuer               string `json:"R.BD.Tuer"`
	Umluft             string `json:"R.BD.Umluft"`
	VerdaTemp          string `json:"R.BD.VerdaTemp"`
}

type Raum_Input struct {
	TauSchwimm string `json:"R.In.TauSchwimm"`
}

type Raum_Output struct {
	AbflussHeiz       string `json:"R.Out.AbflussHeiz"`
	AbtauHeiz         string `json:"R.Out.AbtauHeiz"`
	AbtauMagV         string `json:"R.Out.AbtauMagV"`
	CO2akt            string `json:"R.Out.CO2akt"`
	Doppelklappe      string `json:"R.Out.Doppelklappe"`
	KaltV             string `json:"R.Out.KaltV"`
	MessV             string `json:"R.Out.MessV"`
	N2V               string `json:"R.Out.N2V"`
	O2Luft            string `json:"R.Out.O2Luft"`
	SchnellKuehlAbtau string `json:"R.Out.SchnellKuehlAbtau"`
	SchnellkuehlStart string `json:"R.Out.SchnellkuehlStart"`
	TauMotor          string `json:"R.Out.TauMotor"`
	VerdaDreh         string `json:"R.Out.VerdaDreh"`
	VerdaLuft         string `json:"R.Out.VerdaLuft"`
	VHGA              string `json:"R.Out.VHGA"`
}

type Raum_Parameter struct {
	AbglKontT           string `json:"R.PR.AbglKontT"`
	AbglRaumT           string `json:"R.PR.AbglRaumT"`
	AbglTempAux1        string `json:"R.PR.AbglTempAux1"`
	AbglTempAux2        string `json:"R.PR.AbglTempAux2"`
	AbglTempAux3        string `json:"R.PR.AbglTempAux3"`
	AbglVerdaT          string `json:"R.PR.AbglVerdaT"`
	AbtauEin            string `json:"R.PR.AbtauEin"`
	AbtauTemp           string `json:"R.PR.AbtauTemp"`
	Abtauzeit           string `json:"R.PR.Abtauzeit"`
	AbtauzeitHGA        string `json:"R.PR.AbtauzeitHGA"`
	AlCO2               string `json:"R.PR.AlCO2"`
	AlFrostKontT        string `json:"R.PR.AlFrostKontT"`
	AlO2                string `json:"R.PR.AlO2"`
	AlRaumTLow          string `json:"R.PR.AlRaumTLow"`
	AlRaumWarmEin       string `json:"R.PR.AlRaumWarmEin"`
	ALVerdsTLow         string `json:"R.PR.ALVerdsTLow"`
	CO2Soll             string `json:"R.PR.CO2Soll"`
	Dauer               string `json:"R.PR.Dauer"`
	DiffCO2             string `json:"R.PR.DiffCO2"`
	DiffDruck           string `json:"R.PR.DiffDruck"`
	DiffN2              string `json:"R.PR.DiffN2"`
	DiffO2              string `json:"R.PR.DiffO2"`
	DiffRaumTemp        string `json:"R.PR.DiffRaumTemp"`
	DruckSoll           string `json:"R.PR.DruckSoll"`
	HandAbtau           string `json:"R.PR.HandAbtau"`
	IntvAktLK           string `json:"R.PR.IntvAktLK"`
	IntvAktO2           string `json:"R.PR.IntvAktO2"`
	IntvDauerLK         string `json:"R.PR.IntvDauerLK"`
	IntvDauerO2         string `json:"R.PR.IntvDauerO2"`
	IntvPauseLK         string `json:"R.PR.IntvPauseLK"`
	IntvPauseO2         string `json:"R.PR.IntvPauseO2"`
	MaxVerdaDreh        string `json:"R.PR.MaxVerdaDreh"`
	MinFeucht           string `json:"R.PR.MinFeucht"`
	MinVerdaDreh        string `json:"R.PR.MinVerdaDreh"`
	ModAbtau            string `json:"R.PR.ModAbtau"`
	N2Ein               string `json:"R.PR.N2Ein"`
	N2Modus             string `json:"R.PR.N2Modus"`
	O2LueftAuto         string `json:"R.PR.O2LueftAuto"`
	O2LueftCO2          string `json:"R.PR.O2LueftCO2"`
	O2Luft              string `json:"R.PR.O2Luft"`
	O2Soll              string `json:"R.PR.O2Soll"`
	PausBefeucht        string `json:"R.PR.PausBefeucht"`
	PausUmluft          string `json:"R.PR.PausUmluft"`
	RaumAus             string `json:"R.PR.RaumAus"`
	RaumLeistung        string `json:"R.PR.RaumLeistung"`
	SchnellkuehlMaxZeit string `json:"R.PR.SchnellkuehlMaxZeit"`
	SchnellkuehlMinTemp string `json:"R.PR.SchnellkuehlMinTemp"`
	SchnellkuehlMod     string `json:"R.PR.SchnellkuehlMod"`
	SollTemp            string `json:"R.PR.SollTemp"`
	SollTemp2           string `json:"R.PR.SollTemp2"`
	SumKuehl            string `json:"R.PR.SumKuehl"`
	SumKuehlHGA         string `json:"R.PR.SumKuehlHGA"`
	TauEntleer          string `json:"R.PR.TauEntleer"`
	TauVol              string `json:"R.PR.TauVol"`
	TempSenkEin         string `json:"R.PR.TempSenkEin"`
	TuerInvert          string `json:"R.PR.TuerInvert"`
	ULOEin              string `json:"R.PR.ULOEin"`
	UmluftEin           string `json:"R.PR.UmluftEin"`
	VerdaAuto           string `json:"R.PR.VerdaAuto"`
	VerdDrehRedu        string `json:"R.PR.VerdDrehRedu"`
	VerzVerdaAbtau      string `json:"R.PR.VerzVerdaAbtau"`
	VLuft               string `json:"R.PR.VLuft"`
	ZeitBefeucht        string `json:"R.PR.ZeitBefeucht"`
	ZeitN2              string `json:"R.PR.ZeitN2"`
	ZeitNachVerda       string `json:"R.PR.ZeitNachVerda"`
	ZeitO2Lueft         string `json:"R.PR.ZeitO2Lueft"`
	ZeitScrubb          string `json:"R.PR.ZeitScrubb"`
	ZeitUmluft          string `json:"R.PR.ZeitUmluft"`
}

type Raum_Zaehler struct {
	VortagAbtauEl     string `json:"R.Z.24hAbtauEl"`
	VortagAbtauTakt   string `json:"R.Z.24hAbtauTakt"`
	VortagCO2         string `json:"R.Z.24hCO2"`
	VortagFrostTakt   string `json:"R.Z.24hFrostTakt"`
	VortagKaltFreiEx  string `json:"R.Z.24hKaltFreiEx"`
	VortagKaltSperInt string `json:"R.Z.24hKaltSperInt"`
	VortagKaltVTakt   string `json:"R.Z.24hKaltVTakt"`
	VortagKaltVZeit   string `json:"R.Z.24hKaltVZeit"`
	VortagN2          string `json:"R.Z.24hN2"`
	VortagO2          string `json:"R.Z.24hO2"`
	VortagTau         string `json:"R.Z.24hTau"`
	VortagVerdaZeit   string `json:"R.Z.24hVerdaZeit"`
	BetrVerda         string `json:"R.Z.BetrVerda"`
	KaelteTakte       string `json:"R.Z.KaelteTakte"`
	KaelteVentil      string `json:"R.Z.KaelteVentil"`
	LuefterTakte      string `json:"R.Z.LuefterTakte"`
	LuefterZeit       string `json:"R.Z.LuefterZeit"`
	ZeitUN2Taktemluft string `json:"R.Z.N2Takte"`
	N2VentilZeit      string `json:"R.Z.N2VentilZeit"`
	SaiAbtauEl        string `json:"R.Z.SaiAbtauEl"`
	SaiAbtauTakte     string `json:"R.Z.SaiAbtauTakte"`
	SaiCO2            string `json:"R.Z.SaiCO2"`
	SaiFrostTakt      string `json:"R.Z.SaiFrostTakt"`
	SaiKaltFreiEx     string `json:"R.Z.SaiKaltFreiEx"`
	SaiKaltSperInt    string `json:"R.Z.SaiKaltSperInt"`
	SaiKaltVTakt      string `json:"R.Z.SaiKaltVTakt"`
	SaiKaltVZeit      string `json:"R.Z.SaiKaltVZeit"`
	SaiN2             string `json:"R.Z.SaiN2"`
	SaiO2Lft          string `json:"R.Z.SaiO2Lft"`
	SaiTau            string `json:"R.Z.SaiTau"`
	SaiVerdaZeit      string `json:"R.Z.SaiVerdaZeit"`
	TagAbtauEl        string `json:"R.Z.TagAbtauEl"`
	TagAbtauTakte     string `json:"R.Z.TagAbtauTakte"`
	TagCO2            string `json:"R.Z.TagCO2"`
	TagFrostTakt      string `json:"R.Z.TagFrostTakt"`
	TagKaltFreiEx     string `json:"R.Z.TagKaltFreiEx"`
	TagKaltSperInt    string `json:"R.Z.TagKaltSperInt"`
	TagKaltVTakt      string `json:"R.Z.TagKaltVTakt"`
	TagKaltVZeit      string `json:"R.Z.TagKaltVZeit"`
	TagN2             string `json:"R.Z.TagN2"`
	TagO2             string `json:"R.Z.TagO2"`
	TagTau            string `json:"R.Z.TagTau"`
	TagVerdaZeit      string `json:"R.Z.TagVerdaZeit"`
}

/*
	"K.BD.AlKondMotor"
"A.Z.EnergieAgg"
"D.Al.AScrubDruck"
"D.Al.AScrubMot"
"D.BD.Dn1"
"D.BD.Dn2"
"D.BD.ListeAendern"
"D.BD.ListeLoeschen"
"D.BD.LmSperrScrub"
"D.BD.ManLL"
"D.BD.ManMotorStop"
"D.BD.Manuell"
"D.BD.RaumNrAktiv"
"D.BD.ScrubbDoppKlapp"
"D.BD.ScrubberAktiv"
"D.BD.ScrubberCountDown"
"D.BD.ScrubberSchritt"
"D.BD.ScrubLungeVis"
"D.BD.ScrubManModRnr"
"D.BD.ScruEditPos"
"D.BD.ScruEditRaumNr"
"D.BD.ScubberRaeume"
"D.BD.ScubWartList"
"D.BD.SFCTip"
"D.Out.ScrubMot"
"D.Out.ScrubV1"
"D.Out.ScrubV2"
"D.Out.ScrubV3"
"D.Out.ScrubV5"
"D.Out.ScrubV6"
"D.Out.ScrubV7"
"D.P.ScrubberFreigabe"
"E.BD.Enn01"
"E.BD.Enn02"
"E.BD.Enn03"
"E.BD.Enn04"
"E.BD.Enn05"
"E.BD.Enn06"
"E.BD.Enn07"
"E.BD.Enn08"
"E.BD.Enn09"
"E.BD.Enn10"
"E.BD.Enn11"
"E.BD.Enn12"
"E.BD.Enn13"
"E.BD.Enn14"
"E.BD.Enn15"
"E.BD.Enn16"
"E.BD.Enn17"
"E.BD.Enn18"
"E.BD.Enn19"
"E.BD.Enn20"
"E.P.EVRegelinterv"
"E.P.EVSollwert"
"E.P.EVStartdauer"
"E.P.EVStartPuls"
"J.Z.Energie"

"L.Out.ExVerb"

"S.Al.AConnErr"
"S.Al.AlarmAktiv"
"S.Al.AlarmMerk"
"S.Al.APCO"
"S.Al.APCOe"
"S.Al.AStarklast"
"S.Al.AStromausfall"
"S.Al.AUeberlast"
"S.Al.AWatchdog"
"S.Al.Count"
"S.Al.WTestmessung"
"S.BD.AussenTemp"
"S.BD.Buzzer"
"S.BD.ConError"
"S.BD.EnergieZahler"
"S.BD.freq"
"S.BD.LeistungE"
"S.BD.LeistWatts"
"S.BD.Starklast"
"S.BD.Steuerstromaus"
"S.BD.Sync12Uhr"
"S.BD.TempAbsenk"
"S.BD.VersionNr"
"S.GVL.AggNrVis"
"S.GVL.HDOben1B"
"S.GVL.HDOben1C"
"S.GVL.HDOben2B"
"S.GVL.HDOben2C"
"S.GVL.HDUnten1B"
"S.GVL.HDUnten1C"
"S.GVL.HDUnten2B"
"S.GVL.HDUnten2C"
"S.GVL.KachelAggNr"
"S.GVL.KalCO2AutoLuft"
"S.GVL.KalCO2AutoNull"
"S.GVL.KalCO2AutoPruef"
"S.GVL.KalO2AutoLuft"
"S.GVL.KalO2AutoNull"
"S.GVL.KalO2AutoPruef"
"S.GVL.KondTempSollEff"
"S.GVL.KondTempSollMax"
"S.GVL.KondTempSollMin"
"S.GVL.KontTemp24havg"
"S.GVL.NDOben1B"
"S.GVL.NDOben1C"
"S.GVL.NDOben2B"
"S.GVL.NDOben2C"
"S.GVL.NDueberbreuck"
"S.GVL.NDUnten1B"
"S.GVL.NDUnten1C"
"S.GVL.NDUnten2B"
"S.GVL.NDUnten2C"
"S.GVL.NrRaumBez"
"S.GVL.pdAkiv"
"S.GVL.PIDhochKP"
"S.GVL.PIDhochOfst"
"S.GVL.PIDhochTN"
"S.GVL.PIDhochTV"
"S.GVL.PIDniederKP"
"S.GVL.PIDniederOfst"
"S.GVL.PIDniederTN"
"S.GVL.PIDniederTV"
"S.GVL.PuDoSchwelleC"
"S.GVL.RaumTemp24havg"
"S.GVL.RaumVisible"
"S.GVL.RegelSaugC"
"S.GVL.SammlVordruckC"
"S.GVL.SollEffHDC"
"S.GVL.SollEffNDC"
"S.GVL.TWjahr"
"S.GVL.TWmenge"
"S.GVL.TWmonat"
"S.GVL.TWsollEntf"
"S.GVL.TWtag"
"S.GVL.VerdampfMaxB"
"S.GVL.VerdampfMinB"
"S.GVL.WarnUberC"
"S.In.TempAbsenkExt"
"S.Out.AlHupe"
"S.Out.KlappHeiz"
"S.Out.PCOchecksum"
"S.Out.ResetRelais"
"S.Out.SteuerspanSchalt"
"S.P.AbsenkungAktiv_x"
"S.P.AlleRaeumeAus"
"S.P.AlTempDiffWarm"
"S.P.AlVerzFrost"
"S.P.AlVerzFrostExt"
"S.P.AlVerzRaumKalt"
"S.P.AlVerzRaumWarm"
"S.P.AlVerzVerdStoer"
"S.P.AlVerzWatchdog"
"S.P.AnsauAlsAussTemp"
"S.P.AusZeitNacht"
"S.P.BadarfsWarnschw"
"S.P.Bedarfsschw"
"S.P.EinZeitNacht"
"S.P.EnergieGesamt"
"S.P.FaktorDrehRed"
"S.P.Frostgrenze"
"S.P.FrostgrenzeDiff"
"S.P.LmAktiviert"
"S.P.LuefterNachlauf"
"S.P.MaxWarteKuehl"
"S.P.NiederdruckAbs"
"S.P.RaumZuVerz"
"S.P.ResetAlarm_x"
"S.P.ResetBuzz_x"
"S.P.SperrAlZuWarmTuerAuf"
"S.P.SperrN2beiO2Hand"
"S.P.TauAblassZeit"
"S.P.TauVersuche"
"S.P.TempAbsenk"
"S.P.WarteKuhlende"
"S.P.ZeitBedarfs"
"S.Z.CO2max"
"S.Z.CO2min"
"S.Z.EnergieZahler"
"S.Z.KTmax"
"S.Z.KTmin"
"S.Z.O2max"
"S.Z.O2min"
"S.Z.RTmax"
"S.Z.RTmin"
"V.Al.WLuefterStoer"
"V.BD.VentilatMotStoer"

*/
