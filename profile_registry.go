package sandbox

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/url"
	"strings"
)

// TemplateProfileStore coordinates all preview clients sharing a regional Team.
// A missing row reads as (0, nil, nil). CompareAndSwap atomically creates the
// row for revision zero, or replaces that exact revision. Only contention yields
// (false, nil). A store must be shared and durable across client processes.
type TemplateProfileStore interface {
	Read(context.Context, string) (int64, []byte, error)
	CompareAndSwap(context.Context, string, int64, []byte) (bool, error)
}

type profileRegistry struct {
	store          TemplateProfileStore
	endpoint, team string
}

type profileMember struct {
	CPU            int64             `json:"cpu"`
	MemorySize     int               `json:"memory_size"`
	CloudName      string            `json:"cloud_name"`
	TemplateID     string            `json:"template_id"`
	OperationState string            `json:"operation_state"`
	Error          map[string]string `json:"error,omitempty"`
	Receipt        map[string]string `json:"receipt,omitempty"`
}
type profileFamily struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	DefaultID     string          `json:"default_id"`
	State         string          `json:"state"`
	OperationID   string          `json:"operation_id"`
	Operation     string          `json:"operation"`
	Token         string          `json:"token"`
	Request       map[string]any  `json:"request"`
	CreateRequest map[string]any  `json:"create_request"`
	Members       []profileMember `json:"members"`
}
type profileSource struct {
	PhysicalName string `json:"physical_name,omitempty"`
	DefaultID    string `json:"default_id"`
	PhysicalID   string `json:"physical_id"`
	Name         string `json:"name"`
	FamilyID     string `json:"family_id"`
}
type profileState struct {
	Schema   int                       `json:"schema"`
	Families map[string]*profileFamily `json:"families"`
}

func profileIdentifier() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	h := hex.EncodeToString(raw[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:], nil
}
func (r profileRegistry) scope() (string, error) {
	endpoint := r.endpoint
	if !strings.Contains(endpoint, "://") {
		endpoint = "https://" + endpoint
	}
	u, e := url.Parse(endpoint)
	if e != nil || u.Host == "" || r.team == "" || strings.ContainsAny(r.team, "\r\n") {
		return "", errors.New("sandbox: a regional endpoint and Team ID are required")
	}
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if p := u.Port(); p != "" && !(u.Scheme == "https" && p == "443" || u.Scheme == "http" && p == "80") {
		host += ":" + p
	}
	return u.Scheme + "://" + host + "\n" + r.team, nil
}
func (r profileRegistry) load(ctx context.Context) (int64, *profileState, error) {
	scope, err := r.scope()
	if err != nil {
		return 0, nil, err
	}
	rev, raw, err := r.store.Read(ctx, scope)
	if err != nil {
		return 0, nil, err
	}
	if rev == 0 && len(raw) == 0 {
		return 0, &profileState{Schema: 1, Families: map[string]*profileFamily{}}, nil
	}
	var s profileState
	if !json.Valid(raw) || rev <= 0 {
		return 0, nil, errors.New("sandbox: invalid template registry row")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&s); err != nil {
		return 0, nil, err
	}
	if s.Schema != 1 || s.Families == nil {
		return 0, nil, errors.New("sandbox: unsupported template registry format")
	}
	for k, f := range s.Families {
		if f == nil || f.ID != k || len(f.Members) == 0 {
			return 0, nil, errors.New("sandbox: invalid template registry family")
		}
	}
	return rev, &s, nil
}

var errProfileUnchanged = errors.New("template profile row unchanged")

func (r profileRegistry) change(ctx context.Context, fn func(*profileState) error) error {
	scope, err := r.scope()
	if err != nil {
		return err
	}
	for range 16 {
		rev, s, e := r.load(ctx)
		if e != nil {
			return e
		}
		if e = fn(s); e == errProfileUnchanged {
			return nil
		} else if e != nil {
			return e
		}
		value, e := json.Marshal(s)
		if e != nil {
			return e
		}
		ok, e := r.store.CompareAndSwap(ctx, scope, rev, value)
		if e != nil {
			return e
		}
		if ok {
			return nil
		}
	}
	return errors.New("sandbox: concurrent template changes prevented this operation; query its progress")
}
func (r profileRegistry) Families(ctx context.Context) ([]*profileFamily, error) {
	_, s, e := r.load(ctx)
	if e != nil {
		return nil, e
	}
	out := make([]*profileFamily, 0, len(s.Families))
	for _, f := range s.Families {
		out = append(out, f)
	}
	return out, nil
}
func retiredFamily(f *profileFamily) bool { return f.State == "deleted" || f.State == "cancelled" }
func (r profileRegistry) Lookup(ctx context.Context, id, name, op, token string) (*profileFamily, error) {
	n := 0
	for _, key := range []string{id, name, op, token} {
		if key != "" {
			n++
		}
	}
	if n != 1 {
		return nil, errors.New("sandbox: specify one template ID, name, operation ID, or client token")
	}
	fs, err := r.Families(ctx)
	if err != nil {
		return nil, err
	}
	for _, f := range fs {
		if name != "" && !retiredFamily(f) && f.Name == name || op != "" && f.OperationID == op || token != "" && f.Token == token && (f.Operation == "create" || f.Operation == "cancel") {
			return f, nil
		}
		if id != "" {
			for _, m := range f.Members {
				if m.TemplateID == id {
					return f, nil
				}
			}
		}
	}
	return nil, nil
}

// JSON represents vCPU 4 and 4.0 identically for request replay, including across languages.
func sameProfileRequest(a, b map[string]any) bool {
	norm := func(m map[string]any) (any, error) {
		wire, e := json.Marshal(m)
		if e != nil {
			return nil, e
		}
		var out any
		d := json.NewDecoder(bytes.NewReader(wire))
		d.UseNumber()
		e = d.Decode(&out)
		return out, e
	}
	x, e := norm(a)
	if e != nil {
		return false
	}
	y, e := norm(b)
	return e == nil && equalProfileJSON(x, y)
}
func equalProfileJSON(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			w, ok := y[k]
			if !ok || !equalProfileJSON(v, w) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !equalProfileJSON(x[i], y[i]) {
				return false
			}
		}
		return true
	case json.Number:
		y, ok := b.(json.Number)
		if !ok {
			return false
		}
		l, ok := new(big.Rat).SetString(x.String())
		if !ok {
			return false
		}
		r, ok := new(big.Rat).SetString(y.String())
		return ok && l.Cmp(r) == 0
	default:
		return a == b
	}
}
func equalProfilePlan(a, b []profileMember) bool {
	if len(a) != len(b) {
		return false
	}
	for i, x := range a {
		y := b[i]
		if x.CPU != y.CPU || x.MemorySize != y.MemorySize || x.CloudName != y.CloudName {
			return false
		}
	}
	return true
}
func (r profileRegistry) BeginCreate(ctx context.Context, name, token string, request map[string]any, members []profileMember) (*profileFamily, error) {
	if len(members) == 0 {
		return nil, errors.New("sandbox: at least one template size is required")
	}
	id, err := profileIdentifier()
	if err != nil {
		return nil, err
	}
	if token == "" {
		token = id
	}
	var f *profileFamily
	err = r.change(ctx, func(s *profileState) error {
		for _, p := range s.Families {
			if p.Token == token {
				if p.Name != name || !sameProfileRequest(p.CreateRequest, request) || !equalProfilePlan(p.Members, members) {
					return errors.New("sandbox: the client token belongs to a different template request")
				}
				if p.Operation != "create" || retiredFamily(p) {
					return errors.New("sandbox: this create operation has already completed; query its ID")
				}
				f = p
				return errProfileUnchanged
			}
			if p.Name == name && !retiredFamily(p) {
				return errors.New("sandbox: this template name is already registered in the Team")
			}
		}
		plan := make([]profileMember, len(members))
		for i, m := range members {
			plan[i] = profileMember{CPU: m.CPU, MemorySize: m.MemorySize, CloudName: m.CloudName, OperationState: "pending"}
		}
		f = &profileFamily{ID: id, Name: name, State: "creating", OperationID: id, Operation: "create", Token: token, Request: request, CreateRequest: request, Members: plan}
		s.Families[id] = f
		return nil
	})
	if err != nil {
		return nil, err
	}
	return f, nil
}
func profileOperation(s *profileState, id, op string) (*profileFamily, error) {
	f := s.Families[id]
	if f == nil || op != "" && f.OperationID != op {
		return nil, errors.New("sandbox: this template operation was replaced or is unavailable")
	}
	return f, nil
}
func completeFamily(f *profileFamily) {
	for _, m := range f.Members {
		if m.OperationState != "done" {
			return
		}
	}
	switch f.Operation {
	case "create", "update":
		f.State = "active"
	case "delete":
		f.State = "deleted"
	case "cancel":
		f.State = "cancelled"
	}
}
func (r profileRegistry) BeginChange(ctx context.Context, fid, op string, request map[string]any) (*profileFamily, error) {
	states := map[string]string{"update": "updating", "delete": "deleting", "cancel": "cancelling"}
	if states[op] == "" {
		return nil, errors.New("sandbox: unknown template operation")
	}
	if request == nil {
		request = map[string]any{}
	}
	next, err := profileIdentifier()
	if err != nil {
		return nil, err
	}
	var f *profileFamily
	err = r.change(ctx, func(s *profileState) error {
		var e error
		f, e = profileOperation(s, fid, "")
		if e != nil {
			return e
		}
		if f.Operation == op && (f.State != "active" || op != "update") {
			if !sameProfileRequest(f.Request, request) {
				return errors.New("sandbox: resume the operation with its original parameters")
			}
			return errProfileUnchanged
		}
		if op == "cancel" {
			if f.State != "creating" {
				return errors.New("sandbox: cannot cancel this template operation")
			}
			for _, m := range f.Members {
				if m.OperationState == "in_flight" || m.OperationState == "unknown" {
					return errors.New("sandbox: a physical write is still unresolved")
				}
			}
		} else if f.State != "active" {
			return errors.New("sandbox: the current template operation must finish first")
		}
		f.OperationID = next
		f.Operation = op
		f.Request = request
		f.State = states[op]
		for i := range f.Members {
			m := &f.Members[i]
			m.OperationState = "pending"
			m.Error = nil
			m.Receipt = nil
			if op == "cancel" && m.TemplateID == "" {
				m.OperationState = "done"
			}
		}
		completeFamily(f)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return f, nil
}
func (r profileRegistry) Claim(ctx context.Context, fid, op string, idx int) (bool, error) {
	granted := false
	err := r.change(ctx, func(s *profileState) error {
		granted = false
		f, e := profileOperation(s, fid, op)
		if e != nil {
			return e
		}
		if idx < 0 || idx >= len(f.Members) {
			return errors.New("sandbox: invalid template member")
		}
		m := &f.Members[idx]
		if m.OperationState == "done" {
			return errProfileUnchanged
		}
		if retiredFamily(f) || m.OperationState != "pending" && m.OperationState != "failed" {
			return errors.New("sandbox: previous physical write is unresolved")
		}
		if (f.Operation == "delete" || f.Operation == "cancel") && idx == 0 {
			for _, v := range f.Members[1:] {
				if v.OperationState != "done" {
					return errors.New("sandbox: the default template must be deleted last")
				}
			}
		}
		if f.Operation == "create" && idx != 0 && f.DefaultID == "" {
			return errors.New("sandbox: the default template must be created first")
		}
		m.OperationState = "in_flight"
		m.Error = nil
		granted = true
		return nil
	})
	return granted && err == nil, err
}
func (r profileRegistry) Finish(ctx context.Context, fid, op string, idx int, outcome, id string, detail map[string]string) (*profileFamily, error) {
	if outcome != "done" && outcome != "failed" && outcome != "unknown" {
		return nil, errors.New("sandbox: invalid physical write outcome")
	}
	var f *profileFamily
	err := r.change(ctx, func(s *profileState) error {
		var e error
		f, e = profileOperation(s, fid, op)
		if e != nil {
			return e
		}
		if idx < 0 || idx >= len(f.Members) {
			return errors.New("sandbox: invalid template member")
		}
		m := &f.Members[idx]
		if m.OperationState != "in_flight" {
			return errors.New("sandbox: no matching physical write is in flight")
		}
		if id != "" {
			if m.TemplateID != "" && m.TemplateID != id {
				return errors.New("sandbox: unexpected physical template ID")
			}
			for _, p := range s.Families {
				for j, v := range p.Members {
					if (p.ID != fid || j != idx) && v.TemplateID == id {
						return errors.New("sandbox: physical ID belongs to another member")
					}
				}
			}
			m.TemplateID = id
			if idx == 0 {
				f.DefaultID = id
			}
		}
		if outcome == "done" && m.TemplateID == "" {
			return errors.New("sandbox: successful receipt requires a physical template ID")
		}
		m.OperationState = outcome
		if len(detail) > 0 {
			keys := []string{"code", "request_id"}
			if outcome == "done" {
				keys = []string{"http_status", "code", "message", "request_id"}
			}
			saved := map[string]string{}
			for _, k := range keys {
				if v, ok := detail[k]; ok {
					saved[k] = v
				}
			}
			if outcome == "done" {
				m.Receipt = saved
			} else {
				m.Error = saved
			}
		}
		completeFamily(f)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return f, nil
}
func (r profileRegistry) CheckLaunch(ctx context.Context, fid, op string) error {
	_, s, err := r.load(ctx)
	if err != nil {
		return err
	}
	f, err := profileOperation(s, fid, op)
	if err != nil {
		return err
	}
	if f.State != "active" {
		return errors.New("sandbox: template is not available for launch")
	}
	return nil
}

func sourceKey(scope, id string) string {
	h := sha256.Sum256([]byte(id))
	return scope + "\ninstance:" + hex.EncodeToString(h[:])
}

// The creation was admitted before a later edit or deletion. The original IDs
// remain in the family record and the confirmed Sandbox source is immutable.
func (r profileRegistry) RecordInstance(ctx context.Context, fid, id, sid string) error {
	if sid == "" {
		return nil
	}
	_, s, err := r.load(ctx)
	if err != nil {
		return err
	}
	f, err := profileOperation(s, fid, "")
	if err != nil {
		return err
	}
	var name string
	for _, m := range f.Members {
		if id != "" && m.TemplateID == id {
			name = m.CloudName
			break
		}
	}
	if name == "" {
		return errors.New("sandbox: selected physical template is not a recorded member")
	}
	source := profileSource{PhysicalName: name, DefaultID: f.DefaultID, PhysicalID: id, Name: f.Name, FamilyID: f.ID}
	value, err := json.Marshal(source)
	if err != nil {
		return err
	}
	scope, err := r.scope()
	if err != nil {
		return err
	}
	saved, err := r.store.CompareAndSwap(ctx, sourceKey(scope, sid), 0, value)
	if err != nil || saved {
		return err
	}
	prior, err := r.Instance(ctx, sid)
	if err != nil {
		return err
	}
	if prior == nil || *prior != source {
		return errors.New("sandbox: instance already has a different template source")
	}
	return nil
}

// TemplateProfileRow is one record from an optional bulk store read.
type TemplateProfileRow struct {
	Revision int64
	Value    []byte
}

type profileBulkReader interface {
	ReadMany(context.Context, []string) (map[string]TemplateProfileRow, error)
}

func parseProfileSource(row TemplateProfileRow) (*profileSource, error) {
	if row.Revision == 0 && len(row.Value) == 0 {
		return nil, nil
	}
	var source profileSource
	if row.Revision != 1 || json.Unmarshal(row.Value, &source) != nil || source.DefaultID == "" || source.PhysicalID == "" || source.PhysicalName == "" || source.FamilyID == "" || source.Name == "" {
		return nil, errors.New("sandbox: invalid instance source record")
	}
	return &source, nil
}
func (r profileRegistry) Instance(ctx context.Context, id string) (*profileSource, error) {
	scope, err := r.scope()
	if err != nil {
		return nil, err
	}
	rev, value, err := r.store.Read(ctx, sourceKey(scope, id))
	if err != nil {
		return nil, err
	}
	return parseProfileSource(TemplateProfileRow{rev, value})
}
func (r profileRegistry) Instances(ctx context.Context, ids []string) (map[string]profileSource, error) {
	out := map[string]profileSource{}
	if len(ids) == 0 {
		return out, nil
	}
	scope, err := r.scope()
	if err != nil {
		return nil, err
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = sourceKey(scope, id)
	}
	var rows map[string]TemplateProfileRow
	if store, ok := r.store.(profileBulkReader); ok {
		rows, err = store.ReadMany(ctx, keys)
		if err != nil {
			return nil, err
		}
	}
	for i, k := range keys {
		var row TemplateProfileRow
		if rows != nil {
			var ok bool
			row, ok = rows[k]
			if !ok {
				return nil, errors.New("sandbox: incomplete batch of instance sources")
			}
		} else {
			row.Revision, row.Value, err = r.store.Read(ctx, k)
			if err != nil {
				return nil, err
			}
		}
		source, err := parseProfileSource(row)
		if err != nil {
			return nil, err
		}
		if source != nil {
			out[ids[i]] = *source
		}
	}
	return out, nil
}
