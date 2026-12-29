package rules

// >>>>> lang=en
// DraftBacklog is the drafts of a graph beside its settled requirements.
//
// >>>>> lang=ru
// DraftBacklog — черновики графа рядом с его утверждёнными требованиями.
type DraftBacklog struct {
	Drafts  int
	Settled int
}

// >>>>> lang=en
// Once something is settled, drafts that reach half the number of settled requirements are an overhang to burn down
// not: Fewer drafts, or a graph with nothing settled yet, raise no alarm
//
// >>>>> lang=ru
// Когда хоть что-то утверждено, черновики числом от половины утверждённых требований — навес, который надо разобрать
// not: Если черновиков меньше или ещё ничего не утверждено, тревоги нет
func (b DraftBacklog) IsOverhung() bool { return b.Settled > 0 && 2*b.Drafts >= b.Settled }

// >>>>> lang=en
// CloseableDebt counts the settled requirements a test could prove today and none does.
//
// >>>>> lang=ru
// CloseableDebt — число утверждённых требований, которые тест мог бы доказать сегодня, но ни один не доказывает.
type CloseableDebt struct {
	Count int
}

// >>>>> lang=en
// Unproven requirements a test could close today that are tolerated before the debt is raised
//
// >>>>> lang=ru
// Сколько недоказанных требований, которые тест мог бы закрыть сегодня, терпят, прежде чем сообщить о долге
func (d CloseableDebt) Tolerated() int { return toleratedDebt }

const toleratedDebt = 5

// >>>>> lang=en
// Debt closeable today is put before the reader once it grows past what is tolerated
// not: A few unproven requirements do not raise the debt
//
// >>>>> lang=ru
// О долге, который можно закрыть сегодня, сообщается, когда он перерастает терпимый
// not: О нескольких недоказанных требованиях как о долге не сообщается
func (d CloseableDebt) IsPiledUp() bool { return d.Count > d.Tolerated() }

// >>>>> lang=en
// Aspiration is an assumption being worked toward and the days since it was last stamped.
//
// >>>>> lang=ru
// Aspiration — допущение, к которому идут, и число дней с последней отметки о нём.
type Aspiration struct {
	AgeDays int
}

// >>>>> lang=en
// Days an aspiration may stand without being affirmed again
//
// >>>>> lang=ru
// Сколько дней стремление может стоять без нового подтверждения
func (a Aspiration) DecayDays() int { return AspirationDecayDays }

// AspirationDecayDays is how long an aspiration stays fresh.
const AspirationDecayDays = 14

// >>>>> lang=en
// An aspiration left unaffirmed for too long is put before the reader to affirm or drop
// not: A recently stamped aspiration is left to be worked toward
//
// >>>>> lang=ru
// Стремление, которое слишком долго не подтверждали, выносится читателю: подтвердить или отказаться
// not: Недавно отмеченное стремление не трогают, к нему продолжают идти
func (a Aspiration) IsDecayed() bool { return a.AgeDays > a.DecayDays() }
