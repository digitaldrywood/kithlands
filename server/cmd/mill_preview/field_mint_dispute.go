package main

import "fmt"

const (
	disputeStage = "mint:dispute"
	disputeTooth = "mint:tooth"
	disputeRetry = "mint:retry"
	traceTally   = 1
	hearClaim    = 2
	checkClaim   = 3
	settleClaim  = 5
)

type mintDispute struct {
	Open, Reconsider string
	Wheel, Hearing   riverStep
	Target, Teeth    int
	Turns            []int
	Routes           []mintSettlement
}

type mintSettlement struct {
	Proof                                                 riverStep
	Settlement, Receipt, Posted, Ride, Destination, Close string
}

func (f *fieldSession) checkDispute() error {
	d := f.secondToll.mint.Dispute
	if d.Open == "" || d.Reconsider == "" || d.Wheel.Site != d.Hearing.Site || len(d.Turns) != 2 || len(d.Routes) != 2 || d.Target < 2 || d.Target > d.Teeth || d.Teeth > 30 {
		return fmt.Errorf("invalid tally wheel")
	}
	if d.Turns[0] <= 0 || d.Turns[0] >= d.Teeth || d.Turns[1] >= 0 || d.Turns[1] <= -d.Teeth {
		return fmt.Errorf("invalid tally turns")
	}
	step := d.Teeth
	for _, turn := range d.Turns {
		for turn != 0 {
			step, turn = turn, step%turn
		}
	}
	if (d.Target-1)%step != 0 {
		return fmt.Errorf("unreachable tally tooth")
	}
	steps := []riverStep{d.Wheel, d.Hearing}
	for _, r := range d.Routes {
		if r.Close == "" || r.Settlement == "" || r.Receipt == "" || r.Posted == "" || r.Ride == "" || f.place(r.Destination).ID == "" || r.Proof.Retry == "" {
			return fmt.Errorf("missing tally outcome")
		}
		steps = append(steps, r.Proof)
	}
	for _, s := range steps {
		site := f.place(s.Site)
		if site.Kind != "toll" || !f.inMint(site.point) || len(s.Choices) != 2 || s.Correct < 0 || s.Correct > 1 || s.Line == "" || s.Task == "" {
			return fmt.Errorf("invalid tally station %s", s.Site)
		}
	}
	return nil
}

func (f *fieldSession) disputeOutcome() *mintSettlement {
	k := f.Marks[disputeStage] - settleClaim
	if k < 0 || k >= 2 {
		return nil
	}
	return &f.secondToll.mint.Dispute.Routes[k]
}

func (f *fieldSession) disputeStep(pan riverStep) riverStep {
	d := &f.secondToll.mint.Dispute
	stage := f.Marks[disputeStage]
	switch stage {
	case traceTally:
		s := d.Wheel
		s.Line = fmt.Sprintf(s.Line, 1+f.Marks[disputeTooth])
		return s
	case hearClaim:
		return d.Hearing
	case checkClaim, checkClaim + 1:
		route := stage - checkClaim
		s := d.Routes[route].Proof
		if len(f.rules.Levels) >= 16 {
			s.Line += " " + f.secondToll.shoals.Anvil.Patterns[route].Promise
		}
		if f.Marks[disputeRetry] != 0 {
			s.Line = s.Retry + " " + s.Line
		}
		return s
	}
	if r := f.disputeOutcome(); r != nil {
		pan.Line = r.Settlement
		pan.Choices = []string{r.Close}
	}
	return pan
}

func (f *fieldSession) disputeCard(site string, c *councilCard, add func(string, string)) bool {
	d := &f.secondToll.mint
	j := d.Jobs[4]
	if site == j.Steps[0].Site && f.done(j.Quest.ID) {
		if r := f.disputeOutcome(); r != nil {
			c.Clue = r.Posted
			add("dispute:ride", r.Ride)
			add("leave", d.Leave)
			return true
		}
		return false
	}
	if f.Marks["accepted:"+j.Quest.ID] == 0 || f.done(j.Quest.ID) || f.progress(j.Quest) != 1 {
		return false
	}
	s := f.disputeStep(j.Steps[1])
	if site != s.Site {
		return false
	}
	c.Quest, c.Question, c.Clue = j.Quest.Name, s.Task, s.Line
	stage := f.Marks[disputeStage]
	if stage == 0 || f.disputeOutcome() != nil {
		if stage == 0 {
			add("dispute:open", d.Dispute.Open)
		}
		add("1:0", s.Choices[0])
		return true
	}
	for i, label := range s.Choices {
		add(fmt.Sprintf("dispute:%d:%d:%d", stage, f.Marks[disputeTooth], i), label)
	}
	if stage >= checkClaim {
		add("dispute:back", d.Dispute.Reconsider)
	}
	return true
}

func (f *fieldSession) disputeReply(site, verb string) {
	d := &f.secondToll.mint
	if verb == "dispute:ride" {
		if r := f.disputeOutcome(); r != nil {
			dest := f.place(r.Destination)
			f.warpInFormation(dest.point)
			f.Progress.Message = dest.Name
		}
		return
	}
	stage := f.Marks[disputeStage]
	next := stage
	index := 0
	if verb == fmt.Sprintf("dispute:%d:%d:1", stage, f.Marks[disputeTooth]) {
		index = 1
	}
	switch stage {
	case 0:
		next = traceTally
	case traceTally:
		wheel := &d.Dispute
		tooth := (f.Marks[disputeTooth] + wheel.Turns[index] + wheel.Teeth) % wheel.Teeth
		f.Marks[disputeTooth] = tooth
		if tooth+1 == wheel.Target {
			delete(f.Marks, disputeTooth)
			next = hearClaim
		}
		f.detourHost = site
	case hearClaim:
		next = checkClaim + index
	case checkClaim, checkClaim + 1:
		delete(f.Marks, disputeRetry)
		switch {
		case verb == "dispute:back":
			next = hearClaim
		case index == d.Dispute.Routes[stage-checkClaim].Proof.Correct:
			next = stage + 2
		default:
			f.Marks[disputeRetry] = 1
			f.detourHost = site
		}
	default:
		return
	}
	f.Marks[disputeStage] = next
	f.Progress.Message = f.mintStep(4, 1).Task
	f.dirty = true
}
