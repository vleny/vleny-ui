package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

// The demonstration plant is an R-101 reactor unit. The numbers below are the
// program's own simulation: a first-order process model that makes the
// controls move, not a model of any real vessel.
const (
	scanInterval    = 250 * time.Millisecond
	trendInterval   = time.Second
	historyCapacity = 900  // fifteen minutes at one sample per second
	simSpeed        = 4.0  // process seconds per wall-clock second
	filterTestDP    = 68.0 // differential pressure the filter test injects
)

// pointID names one process point. The strings double as the point's tag name
// and its simulated PLC address, which is what the diagnostics page shows.
type pointID string

const (
	pFeed    pointID = "FT-101"
	pTemp    pointID = "TT-102"
	pPress   pointID = "PT-103"
	pLevel   pointID = "LT-104"
	pOutlet  pointID = "FT-105"
	pProduct pointID = "LT-106"
	pRPM     pointID = "ST-107"
	pPH      pointID = "AT-108"
	pDP      pointID = "DPT-109"
	pHeater  pointID = "TY-110"
	pTempSP  pointID = "TIC-102.SP"
	pFeedSP  pointID = "FIC-101.SP"
)

// pointMeta is one analog point's engineering range and display copy.
type pointMeta struct {
	id       pointID
	label    string
	unit     string
	decimals int
	lo, hi   float64
}

// pointMetas lists the analog points in the order the diagnostics table draws
// them. Setpoints are points too: a real adapter would read them back.
var pointMetas = []pointMeta{
	{pFeed, "进料流量", "m³/h", 1, 0, 25},
	{pTemp, "反应釜温度", "°C", 1, 0, 200},
	{pPress, "反应釜压力", "MPa", 2, 0, 10},
	{pLevel, "反应釜液位", "%", 0, 0, 100},
	{pOutlet, "出料流量", "m³/h", 1, 0, 25},
	{pProduct, "成品罐液位", "%", 0, 0, 100},
	{pRPM, "搅拌转速", "rpm", 0, 0, 400},
	{pPH, "pH 值", "", 2, 0, 14},
	{pDP, "过滤器差压", "kPa", 0, 0, 100},
	{pHeater, "加热输出", "%", 0, 0, 100},
	{pTempSP, "温度设定", "°C", 0, 60, 160},
	{pFeedSP, "进料设定", "m³/h", 1, 0, 20},
}

func metaOf(id pointID) pointMeta {
	for _, p := range pointMetas {
		if p.id == id {
			return p
		}
	}
	return pointMeta{id: id, label: string(id)}
}

// simState is the lagged process state the model integrates each scan.
type simState struct {
	temp, press, level, feed, outlet, product float64
	rpm, ph, dp, heater                       float64
	tempSP, feedSP                            float64
}

// openingState is the steady state the demo starts and resets at. It is the
// equilibrium of the proportional temperature loop: setpoint 90 °C, measured
// 92.2 °C and heater 71 %, so the faceplate shows the loop's static offset
// instead of a cold start. The filter test is already running, which is why the
// opening frame carries the differential-pressure warning.
func openingState() simState {
	return simState{
		temp: 92.2, press: 5.72, level: 56, feed: 12, outlet: 12,
		product: 38, rpm: 320, ph: 7.05, dp: filterTestDP, heater: 71.2,
		tempSP: 90, feedSP: 12,
	}
}

// sample is one trend point.
type sample struct {
	at time.Time
	v  float64
	q  bind.Quality
}

// history is a fixed ring of samples. It is filled before the first frame so
// the trend page opens with a history instead of an empty plot.
type history struct {
	buf  []sample
	next int
	full bool
}

func newHistory(n int) *history { return &history{buf: make([]sample, n)} }

func (h *history) add(s sample) {
	h.buf[h.next] = s
	h.next = (h.next + 1) % len(h.buf)
	if h.next == 0 {
		h.full = true
	}
}

// since returns the samples at or after t, oldest first.
func (h *history) since(t time.Time) []sample {
	n := len(h.buf)
	if !h.full {
		n = h.next
	}
	out := make([]sample, 0, n)
	for i := 0; i < n; i++ {
		idx := h.next - n + i
		for idx < 0 {
			idx += len(h.buf)
		}
		s := h.buf[idx%len(h.buf)]
		if !s.at.Before(t) {
			out = append(out, s)
		}
	}
	return out
}

// writeRecord is one line of the operator's write journal.
type writeRecord struct {
	at     time.Time
	point  pointID
	value  string
	result string
	ok     bool
}

// alarmEvent is one alarm lifecycle entry for the event log.
type alarmEvent struct {
	at    time.Time
	kind  string // 发生, 恢复, 确认
	level industrial.AlarmLevel
	title string
}

// alarmState is the runtime of one alarm definition.
type alarmState struct {
	active bool
	alarm  industrial.Alarm
}

// alarmDef is one alarm condition. trip raises it, hold keeps it raised until
// the value leaves the clear band, which is the hysteresis a real alarm server
// uses to stop a value that hovers at the threshold from chattering.
type alarmDef struct {
	id     string
	level  industrial.AlarmLevel
	title  string
	source string
	trip   func(*model) bool
	hold   func(*model) bool
	detail func(*model) string
}

// alarms is the demonstration unit's alarm list. Levels and thresholds are the
// program's own; the kit holds no alarm model at all.
var alarms = []alarmDef{
	{
		id: "comm", level: industrial.AlarmCritical,
		title: "PLC 通信中断", source: "通信",
		trip: func(m *model) bool { return !m.online },
		hold: func(m *model) bool { return !m.online },
		detail: func(*model) string {
			return "轮询已停止，所有读数保持最后一次缓存值并标记为坏值。"
		},
	},
	{
		id: "sensor", level: industrial.AlarmCritical,
		title: "仪表信号坏值", source: "仪表",
		trip: func(m *model) bool { return m.online && len(m.badPoints()) > 0 },
		hold: func(m *model) bool { return m.online && len(m.badPoints()) > 0 },
		detail: func(m *model) string {
			return "信号坏值：" + strings.Join(m.badPoints(), "、") + "。"
		},
	},
	{
		id: "press-hihi", level: industrial.AlarmCritical,
		title: "反应釜压力高高", source: "PT-103",
		trip: func(m *model) bool { return m.state.press >= 7.6 },
		hold: func(m *model) bool { return m.state.press >= 7.2 },
		detail: func(*model) string {
			return "压力超过 7.6 MPa，应打开泄压回路并降低加热输出。"
		},
	},
	{
		id: "press-hi", level: industrial.AlarmWarning,
		title: "反应釜压力偏高", source: "PT-103",
		trip: func(m *model) bool { return m.state.press >= 6.6 },
		hold: func(m *model) bool { return m.state.press >= 6.2 },
		detail: func(*model) string {
			return "压力超过 6.6 MPa，检查温度设定与出口阀位。"
		},
	},
	{
		id: "temp-hi", level: industrial.AlarmWarning,
		title: "反应釜温度偏高", source: "TT-102",
		trip: func(m *model) bool { return m.state.temp >= 120 },
		hold: func(m *model) bool { return m.state.temp >= 114 },
		detail: func(*model) string {
			return "温度超过 120 °C，确认温度设定值与加热输出。"
		},
	},
	{
		id: "level-hihi", level: industrial.AlarmCritical,
		title: "反应釜液位高高", source: "LT-104",
		trip: func(m *model) bool { return m.state.level >= 92 },
		hold: func(m *model) bool { return m.state.level >= 88 },
		detail: func(*model) string {
			return "液位超过 92%，出料泵可能停止；防止溢流。"
		},
	},
	{
		id: "level-hi", level: industrial.AlarmWarning,
		title: "反应釜液位偏高", source: "LT-104",
		trip: func(m *model) bool { return m.state.level >= 80 },
		hold: func(m *model) bool { return m.state.level >= 75 },
		detail: func(*model) string {
			return "液位超过 80%，检查出料泵与进料设定。"
		},
	},
	{
		id: "level-lo", level: industrial.AlarmWarning,
		title: "反应釜液位偏低", source: "LT-104",
		trip: func(m *model) bool { return m.state.level <= 18 },
		hold: func(m *model) bool { return m.state.level <= 24 },
		detail: func(*model) string {
			return "液位低于 18%，避免加热器干烧。"
		},
	},
	{
		id: "feed-lo", level: industrial.AlarmWarning,
		title: "进料流量低", source: "FT-101",
		trip: func(m *model) bool { return m.state.feed <= 2 },
		hold: func(m *model) bool { return m.state.feed <= 3 },
		detail: func(*model) string {
			return "进料低于 2 m³/h，检查进料泵与流量设定。"
		},
	},
	{
		id: "product-hi", level: industrial.AlarmWarning,
		title: "成品罐液位偏高", source: "LT-106",
		trip: func(m *model) bool { return m.state.product >= 90 },
		hold: func(m *model) bool { return m.state.product >= 85 },
		detail: func(*model) string {
			return "成品罐液位超过 90%，安排转料。"
		},
	},
	{
		id: "filter-dp", level: industrial.AlarmWarning,
		title: "过滤器差压偏高", source: "DPT-109",
		trip: func(m *model) bool { return m.state.dp >= 60 },
		hold: func(m *model) bool { return m.state.dp >= 55 },
		detail: func(*model) string {
			return "过滤器差压超过 60 kPa，建议在下一批次前更换滤芯。"
		},
	},
}

// model owns the simulated plant. The interface thread only reads tag
// snapshots and calls the locked methods; the scan goroutine only calls Step.
type model struct {
	mu    sync.Mutex
	clock func() time.Time
	wake  func()

	online          bool
	auto            bool
	heaterManual    float64
	pump, agitator  bool
	filterTestUntil time.Time
	faults          map[pointID]bind.Quality

	state                simState
	tags                 map[pointID]*bind.Tag[float64]
	pumpTag, agitatorTag *bind.Tag[bool]

	hist       map[pointID]*history
	lastSample time.Time
	lastTick   time.Time

	pending map[pointID]pendingWrite
	writes  []writeRecord

	alarmState map[string]*alarmState
	events     []alarmEvent

	started time.Time
	steps   int
	rng     *rand.Rand
}

type pendingWrite struct {
	value   float64
	applyAt time.Time
}

func newModel() *model {
	now := time.Now()
	m := &model{
		clock:        time.Now,
		online:       true,
		auto:         true,
		heaterManual: 71.2,
		pump:         true,
		agitator:     true,
		faults:       map[pointID]bind.Quality{},
		tags:         map[pointID]*bind.Tag[float64]{},
		hist:         map[pointID]*history{},
		pending:      map[pointID]pendingWrite{},
		alarmState:   map[string]*alarmState{},
		started:      now,
		lastTick:     now,
		rng:          rand.New(rand.NewSource(20261130)),
		state:        openingState(),
	}
	for _, p := range pointMetas {
		t := &bind.Tag[float64]{Name: string(p.id), Unit: p.unit}
		m.tags[p.id] = t
		m.hist[p.id] = newHistory(historyCapacity)
	}
	m.tags[pTempSP].SetSend(func(v float64) error { return m.writeSetpoint(pTempSP, v) })
	m.tags[pFeedSP].SetSend(func(v float64) error { return m.writeSetpoint(pFeedSP, v) })
	m.pumpTag = &bind.Tag[bool]{Name: "P-102.RUN"}
	m.agitatorTag = &bind.Tag[bool]{Name: "M-101.RUN"}

	m.warm(now)
	// Start with the filter near its warning band so the first frame has an
	// alarm to show; it clears by itself after a minute.
	m.filterTestUntil = now.Add(45 * time.Second)
	m.publishAll(now)
	m.logEvent(now, "发生", m.raiseLocked("filter-dp", now))
	return m
}

// warm fills fifteen minutes of history and the first tag readings. The
// waveform is synthetic: it gives the trend page a past without replaying the
// model for a quarter of an hour at startup.
func (m *model) warm(now time.Time) {
	// Each wave is phased to end at the opening state, so the newest sample
	// and the first live reading meet without a jump at the right edge.
	for i := historyCapacity; i >= 1; i-- {
		at := now.Add(-time.Duration(i) * time.Second)
		d := float64(i) // seconds before now; sin(0) at the newest sample
		m.hist[pFeed].add(sample{at, 12 + 0.5*math.Sin(d/29), bind.Good})
		m.hist[pTemp].add(sample{at, 92.2 + 0.7*math.Sin(d/47), bind.Good})
		m.hist[pPress].add(sample{at, 5.72 + 0.05*math.Sin(d/31), bind.Good})
		m.hist[pLevel].add(sample{at, 56 + 1.4*math.Sin(d/52), bind.Good})
		m.hist[pOutlet].add(sample{at, 12 + 0.45*math.Sin(d/27), bind.Good})
		m.hist[pProduct].add(sample{at, 38 + 0.3*math.Sin(d/53), bind.Good})
		m.hist[pRPM].add(sample{at, 320 + 2*math.Sin(d/17), bind.Good})
		m.hist[pPH].add(sample{at, 7.05 + 0.09*math.Sin(d/63), bind.Good})
		m.hist[pDP].add(sample{at, 44.4 + 1.6*math.Sin(d/41), bind.Good})
		m.hist[pHeater].add(sample{at, 71.2 + 1.2*math.Sin(d/37), bind.Good})
		m.hist[pTempSP].add(sample{at, 90, bind.Good})
		m.hist[pFeedSP].add(sample{at, 12, bind.Good})
	}
	m.sampleHistory(now)
}

// SetWake installs the frame request. The scan loop calls it after publishing
// readings; an adapter would install Context.Invalidate the same way.
func (m *model) SetWake(fn func()) {
	m.mu.Lock()
	m.wake = fn
	m.mu.Unlock()
}

// Start runs the scan loop until stop is called. It returns immediately.
func (m *model) Start() (stop func()) {
	ticker := time.NewTicker(scanInterval)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case now := <-ticker.C:
				m.Step(now)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			ticker.Stop()
			close(done)
		})
	}
}

// Step advances the process by the elapsed time, publishes readings, samples
// the trend and re-evaluates every alarm. It is the adapter's poll loop.
func (m *model) Step(now time.Time) {
	m.mu.Lock()
	dt := now.Sub(m.lastTick).Seconds()
	m.lastTick = now
	if dt <= 0 {
		m.mu.Unlock()
		return
	}
	if dt > 2 {
		dt = 2
	}
	if !m.online {
		// The link is down, the HMI is not: keep waking the frame so the clock,
		// uptime and reading ages move while the values stay frozen.
		wake := m.wake
		m.mu.Unlock()
		if wake != nil {
			wake()
		}
		return
	}
	m.applyPending(now)
	m.advance(dt, now)
	if now.Sub(m.lastSample) >= trendInterval {
		m.sampleHistory(now)
	}
	m.publishAll(now)
	m.evaluate(now)
	m.steps++
	wake := m.wake
	m.mu.Unlock()
	if wake != nil {
		wake()
	}
}

// advance integrates one scan of the demonstration process. dt is real time;
// the model multiplies it by simSpeed so a shift of behavior fits a demo.
func (m *model) advance(dt float64, now time.Time) {
	s := &m.state
	dt *= simSpeed
	noise := func(amp float64) float64 { return (m.rng.Float64()*2 - 1) * amp }

	if m.auto {
		target := clamp(80+(s.tempSP-s.temp)*4, 0, 100)
		s.heater += (target - s.heater) * clamp(dt/2, 0, 1)
	} else {
		s.heater += (m.heaterManual - s.heater) * clamp(dt/1.5, 0, 1)
	}

	s.feed += (s.feedSP-s.feed)*clamp(dt/2.5, 0, 1) + noise(0.12)
	s.feed = clamp(s.feed, 0, 25)

	if m.pump {
		target := clamp(s.feed*0.92+(s.level-40)*0.06, 0, 20)
		s.outlet += (target - s.outlet) * clamp(dt/2, 0, 1)
	} else {
		s.outlet += (0 - s.outlet) * clamp(dt/1.2, 0, 1)
	}
	s.outlet = clamp(s.outlet, 0, 25)

	s.level = clamp(s.level+(s.feed-s.outlet)*dt/20, 0, 100)
	// The product tank is large: production adds a point or two per minute, so
	// the level drifts slowly instead of filling the gauge within a shift.
	s.product = clamp(s.product+s.outlet*dt/1200, 0, 100)

	cool := (s.temp - 25) * 0.03
	if !m.agitator {
		cool *= 0.72
	}
	s.temp += (s.heater/100*3.0-cool-s.feed*0.01)*dt + noise(0.05)
	s.temp = clamp(s.temp, 0, 220)

	pressTarget := 2.2 + s.temp*0.028 + s.level*0.012 + s.feed*0.01
	if m.agitator {
		pressTarget += 0.15
	}
	s.press += (pressTarget-s.press)*clamp(dt/6, 0, 1) + noise(0.02)
	s.press = clamp(s.press, 0, 10)

	dpTarget := 18 + s.feed*2.2
	if now.Before(m.filterTestUntil) {
		dpTarget = filterTestDP
	}
	s.dp += (dpTarget - s.dp) * clamp(dt/4, 0, 1)

	rpmTarget := 0.0
	if m.agitator {
		rpmTarget = 320
	}
	s.rpm += (rpmTarget - s.rpm) * clamp(dt/2, 0, 1)
	s.ph = 7.05 + 0.11*math.Sin(now.Sub(m.started).Seconds()/35) + noise(0.008)
}

// sampleHistory appends one trend point per analog point.
func (m *model) sampleHistory(now time.Time) {
	for _, p := range pointMetas {
		q := bind.Good
		if f, ok := m.faults[p.id]; ok {
			q = f
		}
		m.hist[p.id].add(sample{now, m.valueLocked(p.id), q})
	}
	m.lastSample = now
}

// publishAll writes the current state into every tag. Quality comes from the
// offline flag and the injected faults; the value is the cache, never a read.
func (m *model) publishAll(now time.Time) {
	for _, p := range pointMetas {
		q := bind.Good
		if !m.online {
			q = bind.Bad
		} else if f, ok := m.faults[p.id]; ok {
			q = f
		}
		m.tags[p.id].Publish(bind.Reading[float64]{
			Value: m.valueLocked(p.id), Quality: q, At: now,
		})
	}
	m.publishBool(m.pumpTag, m.pump, now)
	m.publishBool(m.agitatorTag, m.agitator, now)
}

func (m *model) publishBool(t *bind.Tag[bool], v bool, now time.Time) {
	q := bind.Good
	if !m.online {
		q = bind.Bad
	}
	t.Publish(bind.Reading[bool]{Value: v, Quality: q, At: now})
}

// valueLocked maps a point onto the process state.
func (m *model) valueLocked(p pointID) float64 {
	s := m.state
	switch p {
	case pFeed:
		return s.feed
	case pTemp:
		return s.temp
	case pPress:
		return s.press
	case pLevel:
		return s.level
	case pOutlet:
		return s.outlet
	case pProduct:
		return s.product
	case pRPM:
		return s.rpm
	case pPH:
		return s.ph
	case pDP:
		return s.dp
	case pHeater:
		return s.heater
	case pTempSP:
		return s.tempSP
	case pFeedSP:
		return s.feedSP
	}
	return 0
}

// applyPending confirms queued setpoint writes whose simulated PLC delay has
// passed. The new value is published only now, so the knob keeps its draft
// until the readback actually arrives.
func (m *model) applyPending(now time.Time) {
	for id, w := range m.pending {
		if now.Before(w.applyAt) {
			continue
		}
		switch id {
		case pTempSP:
			m.state.tempSP = w.value
		case pFeedSP:
			m.state.feedSP = w.value
		}
		m.publishPoint(id, now)
		m.recordWrite(now, id, fmtPoint(id, w.value), "设备已确认", true)
		delete(m.pending, id)
	}
}

// writeSetpoint is the Sink the knobs write through. It checks the link,
// queues the value and returns without waiting for the device.
func (m *model) writeSetpoint(p pointID, v float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	if !m.online {
		m.recordWrite(now, p, fmtPoint(p, v), "失败：通信中断", false)
		return fmt.Errorf("通信中断，设定值未下发")
	}
	pending, busy := m.pending[p]
	if !busy || math.Abs(pending.value-v) > 1e-9 {
		m.pending[p] = pendingWrite{value: v, applyAt: now.Add(700 * time.Millisecond)}
		m.recordWrite(now, p, fmtPoint(p, v), "已下发，等待回读", true)
	}
	return nil
}

// SetPump starts or stops the outlet pump.
func (m *model) SetPump(on bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	if !m.online {
		m.recordWrite(now, pOutlet, boolValue(on), "失败：通信中断", false)
		return fmt.Errorf("通信中断，无法操作出料泵")
	}
	if m.pump == on {
		return nil
	}
	m.pump = on
	m.publishBool(m.pumpTag, on, now)
	m.recordWrite(now, pOutlet, boolValue(on), "设备已确认", true)
	return nil
}

// SetAgitator starts or stops the agitator. Stopping it above the interlock
// temperature is refused, which the control page shows as a disabled switch.
func (m *model) SetAgitator(on bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	if !m.online {
		m.recordWrite(now, pRPM, boolValue(on), "失败：通信中断", false)
		return fmt.Errorf("通信中断，无法操作搅拌器")
	}
	if !on && m.state.temp >= 112 {
		m.recordWrite(now, pRPM, boolValue(on), "拒绝：高温联锁", false)
		return fmt.Errorf("高温联锁：温度高于 112 °C，禁止停止搅拌器")
	}
	if m.agitator == on {
		return nil
	}
	m.agitator = on
	m.publishBool(m.agitatorTag, on, now)
	m.recordWrite(now, pRPM, boolValue(on), "设备已确认", true)
	return nil
}

// AgitatorLocked reports the high-temperature interlock.
func (m *model) AgitatorLocked() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.temp >= 112
}

// SetAuto switches between closed-loop and manual heat output. A lost link
// refuses the change; the page disables the control too, so this is the guard
// for anything that writes around it.
func (m *model) SetAuto(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.online {
		return
	}
	m.auto = on
	m.recordWrite(m.clock(), pHeater, modeValue(on), "操作员设定", true)
}

// SetHeater sets the manual heat output.
func (m *model) SetHeater(v float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.online {
		return
	}
	m.heaterManual = clamp(v, 0, 100)
}

// EmergencyStop drops the heat output and stops both machines.
func (m *model) EmergencyStop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	m.auto = false
	m.heaterManual = 0
	m.pump = false
	m.agitator = false
	m.publishBool(m.pumpTag, false, now)
	m.publishBool(m.agitatorTag, false, now)
	m.recordWrite(now, pHeater, "0", "紧急停止", true)
	m.evaluate(now)
}

// SetOnline connects or drops the simulated link. Offline freezes the process
// and republishes every reading as Bad, which is what a lost adapter does.
func (m *model) SetOnline(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.online == on {
		return
	}
	now := m.clock()
	m.online = on
	if on {
		m.lastTick = now
		m.publishAll(now)
	} else {
		for _, p := range pointMetas {
			m.tags[p.id].Publish(bind.Reading[float64]{
				Value: m.valueLocked(p.id), Quality: bind.Bad, At: now,
			})
		}
		m.publishBool(m.pumpTag, m.pump, now)
		m.publishBool(m.agitatorTag, m.agitator, now)
	}
	m.evaluate(now)
}

// SetFault injects a quality into one point. Good removes the injection.
func (m *model) SetFault(p pointID, q bind.Quality) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if q == bind.Good {
		delete(m.faults, p)
	} else {
		m.faults[p] = q
	}
	now := m.clock()
	if m.online {
		m.publishPoint(p, now)
	}
	m.evaluate(now)
}

// RaiseFilterTest drives the filter differential pressure into its warning
// band for a few seconds, so the alarm page can show a full lifecycle.
func (m *model) RaiseFilterTest() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	m.filterTestUntil = now.Add(15 * time.Second)
	m.state.dp = filterTestDP
	m.publishPoint(pDP, now)
	m.evaluate(now)
}

// Reset returns the simulator to its opening state.
func (m *model) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	m.online = true
	m.auto = true
	m.heaterManual = 71.2
	m.pump = true
	m.agitator = true
	m.filterTestUntil = now.Add(45 * time.Second)
	m.faults = map[pointID]bind.Quality{}
	m.pending = map[pointID]pendingWrite{}
	m.writes = nil
	m.events = nil
	m.alarmState = map[string]*alarmState{}
	m.started = now
	m.lastTick = now
	m.steps = 0
	m.state = openingState()
	for _, h := range m.hist {
		h.next, h.full = 0, false
	}
	m.warm(now)
	m.publishAll(now)
	// evaluate trips the seeded filter warning and logs it once; raising it here
	// as well would write a duplicate "发生" event.
	m.evaluate(now)
}

// evaluate runs every alarm definition with hysteresis.
func (m *model) evaluate(now time.Time) {
	for _, def := range alarms {
		st := m.alarmState[def.id]
		if st == nil {
			st = &alarmState{}
			m.alarmState[def.id] = st
		}
		on := def.trip(m)
		if st.active {
			on = def.hold(m)
		}
		switch {
		case on && !st.active:
			st.active = true
			st.alarm = industrial.Alarm{
				ID: def.id, Level: def.level, Title: def.title,
				Detail: def.detail(m), At: now,
			}
			m.logEvent(now, "发生", st.alarm)
		case !on && st.active:
			st.active = false
			m.logEvent(now, "恢复", st.alarm)
			st.alarm.Acked = true
		}
	}
}

// raiseLocked builds and activates one alarm by ID, for the opening warning.
func (m *model) raiseLocked(id string, now time.Time) industrial.Alarm {
	for _, def := range alarms {
		if def.id != id {
			continue
		}
		st := &alarmState{active: true}
		st.alarm = industrial.Alarm{
			ID: def.id, Level: def.level, Title: def.title,
			Detail: def.detail(m), At: now,
		}
		m.alarmState[id] = st
		return st.alarm
	}
	return industrial.Alarm{}
}

func (m *model) logEvent(now time.Time, kind string, a industrial.Alarm) {
	if a.Title == "" {
		return
	}
	m.events = append([]alarmEvent{{
		at: now, kind: kind, level: a.Level, title: a.Title,
	}}, m.events...)
	if len(m.events) > 80 {
		m.events = m.events[:80]
	}
}

func (m *model) recordWrite(now time.Time, p pointID, value, result string, ok bool) {
	m.writes = append([]writeRecord{{
		at: now, point: p, value: value, result: result, ok: ok,
	}}, m.writes...)
	if len(m.writes) > 30 {
		m.writes = m.writes[:30]
	}
}

func (m *model) publishPoint(p pointID, now time.Time) {
	q := bind.Good
	if f, ok := m.faults[p]; ok {
		q = f
	}
	m.tags[p].Publish(bind.Reading[float64]{
		Value: m.valueLocked(p), Quality: q, At: now,
	})
}

func (m *model) badPoints() []string {
	var out []string
	for _, p := range pointMetas {
		if m.faults[p.id] == bind.Bad {
			out = append(out, p.label+"（"+string(p.id)+"）")
		}
	}
	return out
}

// ---- Read API used by the interface ----

// Tag returns the analog point's binding for controls that take a Source.
func (m *model) Tag(p pointID) *bind.Tag[float64] { return m.tags[p] }

// PumpTag and AgitatorTag return the discrete bindings.
func (m *model) PumpTag() *bind.Tag[bool]     { return m.pumpTag }
func (m *model) AgitatorTag() *bind.Tag[bool] { return m.agitatorTag }

func (m *model) Reading(p pointID) bind.Reading[float64] {
	t := m.tags[p]
	if t == nil {
		return bind.Reading[float64]{Quality: bind.Bad}
	}
	return t.Snapshot()
}

func (m *model) BoolReading(p pointID) bind.Reading[bool] {
	switch p {
	case pOutlet:
		return m.pumpTag.Snapshot()
	case pRPM:
		return m.agitatorTag.Snapshot()
	}
	return bind.Reading[bool]{Quality: bind.Bad}
}

func (m *model) Samples(p pointID, since time.Time) []sample {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := m.hist[p]
	if h == nil {
		return nil
	}
	return h.since(since)
}

func (m *model) Online() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.online
}

func (m *model) Auto() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.auto
}

func (m *model) HeaterManual() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.heaterManual
}

func (m *model) Pump() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pump
}

func (m *model) Fault(p pointID) bind.Quality {
	m.mu.Lock()
	defer m.mu.Unlock()
	if q, ok := m.faults[p]; ok {
		return q
	}
	return bind.Good
}

func (m *model) ActiveAlarms() []industrial.Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]industrial.Alarm, 0, len(m.alarmState))
	for _, st := range m.alarmState {
		if st.active {
			out = append(out, st.alarm)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level > out[j].Level
		}
		return out[i].At.After(out[j].At)
	})
	return out
}

func (m *model) UnackedCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, st := range m.alarmState {
		if st.active && !st.alarm.Acked {
			n++
		}
	}
	return n
}

// SourceOf returns the point or subsystem an alarm belongs to.
func (m *model) SourceOf(id string) string {
	for _, def := range alarms {
		if def.id == id {
			return def.source
		}
	}
	return ""
}

func (m *model) Ack(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.alarmState[id]
	if st == nil || !st.active || st.alarm.Acked {
		return false
	}
	st.alarm.Acked = true
	m.logEvent(m.clock(), "确认", st.alarm)
	return true
}

func (m *model) AckAll() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, st := range m.alarmState {
		if st.active && !st.alarm.Acked {
			st.alarm.Acked = true
			m.logEvent(m.clock(), "确认", st.alarm)
			n++
		}
	}
	return n
}

func (m *model) Events(limit int) []alarmEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > len(m.events) {
		limit = len(m.events)
	}
	out := make([]alarmEvent, limit)
	copy(out, m.events[:limit])
	return out
}

func (m *model) WriteLog(limit int) []writeRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > len(m.writes) {
		limit = len(m.writes)
	}
	out := make([]writeRecord, limit)
	copy(out, m.writes[:limit])
	return out
}

// Uptime is the running time of the demonstration shift.
func (m *model) Uptime() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.clock().Sub(m.started)
}

func (m *model) Scans() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.steps
}

// ---- Small helpers ----

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func boolValue(on bool) string {
	if on {
		return "启动"
	}
	return "停止"
}

func modeValue(auto bool) string {
	if auto {
		return "自动"
	}
	return "手动"
}

func fmtPoint(p pointID, v float64) string {
	meta := metaOf(p)
	return fmt.Sprintf("%.*f", meta.decimals, v)
}
