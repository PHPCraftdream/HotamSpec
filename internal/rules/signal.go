package rules

// DraftBacklog is the drafts of a graph beside its settled requirements.
type DraftBacklog struct {
	Drafts  int
	Settled int
}

// Once something is settled, drafts that reach half the number of settled requirements are an overhang to burn down
// not: Fewer drafts, or a graph with nothing settled yet, raise no alarm
func (b DraftBacklog) IsOverhung() bool { return b.Settled > 0 && 2*b.Drafts >= b.Settled }

// CloseableDebt counts the settled requirements a test could prove today and none does.
type CloseableDebt struct {
	Count int
}

// Unproven requirements a test could close today that are tolerated before the debt is raised
func (d CloseableDebt) Tolerated() int { return toleratedDebt }

const toleratedDebt = 5

// Debt closeable today is put before the reader once it grows past what is tolerated
// not: A few unproven requirements do not raise the debt
func (d CloseableDebt) IsPiledUp() bool { return d.Count > d.Tolerated() }

// Aspiration is an assumption being worked toward and the days since it was last stamped.
type Aspiration struct {
	AgeDays int
}

// Days an aspiration may stand without being affirmed again
func (a Aspiration) DecayDays() int { return AspirationDecayDays }

// AspirationDecayDays is how long an aspiration stays fresh.
const AspirationDecayDays = 14

// An aspiration left unaffirmed for too long is put before the reader to affirm or drop
// not: A recently stamped aspiration is left to be worked toward
func (a Aspiration) IsDecayed() bool { return a.AgeDays > a.DecayDays() }
