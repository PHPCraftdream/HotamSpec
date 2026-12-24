package loader

// oneWayDoor is a manifest opt-in that graph.lock pins once observed.
type oneWayDoor struct {
	key, value string
	declared   func(*DomainManifest) string
	pin        func(*lockData) *bool
}

func (d oneWayDoor) open(m *DomainManifest) bool { return d.declared(m) == d.value }

var (
	disciplineDoor = oneWayDoor{"discipline", DisciplineFull,
		func(m *DomainManifest) string { return m.Discipline },
		func(l *lockData) *bool { return &l.DisciplineFullObserved }}
	claimAuthorityDoor = oneWayDoor{"claim_authority", ClaimAuthorityScenario,
		func(m *DomainManifest) string { return m.ClaimAuthority },
		func(l *lockData) *bool { return &l.ClaimAuthorityScenarioObserved }}
	publicSurfaceAuthorityDoor = oneWayDoor{"public_surface_authority", PublicSurfaceAuthorityLinked,
		func(m *DomainManifest) string { return m.PublicSurfaceAuthority },
		func(l *lockData) *bool { return &l.PublicSurfaceAuthorityLinkedObserved }}
	scenarioAuthorityDoor = oneWayDoor{"scenario_authority", ScenarioAuthorityQuality,
		func(m *DomainManifest) string { return m.ScenarioAuthority },
		func(l *lockData) *bool { return &l.ScenarioAuthorityQualityObserved }}
	atomShapeDoor = oneWayDoor{"atom_shape", AtomShapeStrict,
		func(m *DomainManifest) string { return m.AtomShape },
		func(l *lockData) *bool { return &l.AtomShapeStrictObserved }}

	oneWayDoors = []oneWayDoor{disciplineDoor, claimAuthorityDoor, publicSurfaceAuthorityDoor, scenarioAuthorityDoor, atomShapeDoor}
)
