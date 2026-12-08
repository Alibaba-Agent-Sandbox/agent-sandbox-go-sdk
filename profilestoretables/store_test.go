package profilestoretables

import (
	"context"
	"errors"
	"testing"

	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
)

type rowClient struct {
	read    *tablestore.GetRowRequest
	write   *tablestore.PutRowRequest
	result  *tablestore.GetRowResponse
	failure error
	batch   *tablestore.BatchGetRowResponse
	batches int
}

func (c *rowClient) GetRow(r *tablestore.GetRowRequest) (*tablestore.GetRowResponse, error) {
	c.read = r
	return c.result, c.failure
}

func (c *rowClient) PutRow(r *tablestore.PutRowRequest) (*tablestore.PutRowResponse, error) {
	c.write = r
	return &tablestore.PutRowResponse{}, c.failure
}

func TestAbsentThenExactRevision(t *testing.T) {
	c := &rowClient{}
	s := Store{client: c, table: "profiles"}
	ctx := context.Background()
	state := []byte(`{"name":"月报"}`)
	ok, err := s.CompareAndSwap(ctx, "team", 0, state)
	if err != nil || !ok {
		t.Fatalf("reserve: %v", err)
	}
	change := c.write.PutRowChange
	if change.TableName != "profiles" || change.PrimaryKey.PrimaryKeys[0].Value != "team" ||
		change.Columns[0].Value != int64(1) || change.Columns[1].Value != string(state) ||
		change.Condition.RowExistenceExpectation != tablestore.RowExistenceExpectation_EXPECT_NOT_EXIST {
		t.Fatal("first write must create a previously absent scope with revision one")
	}
	ok, err = s.CompareAndSwap(ctx, "team", 1, state)
	if err != nil || !ok {
		t.Fatalf("update: %v", err)
	}
	change = c.write.PutRowChange
	f := change.Condition.ColumnCondition.(*tablestore.SingleColumnCondition)
	if change.Columns[0].Value != int64(2) || change.Condition.RowExistenceExpectation != tablestore.RowExistenceExpectation_EXPECT_EXIST ||
		*f.ColumnName != "revision" || *f.Comparator != tablestore.CT_EQUAL || f.ColumnValue != int64(1) ||
		!f.LatestVersionOnly || !f.FilterIfMissing {
		t.Fatal("updates must compare the latest existing version and reject a missing revision")
	}
}

func TestReadMissingAndMalformedRecords(t *testing.T) {
	c := &rowClient{result: &tablestore.GetRowResponse{}}
	s := Store{client: c, table: "store"}
	ctx := context.Background()
	if rev, data, err := s.Read(ctx, "scope1"); err != nil || rev != 0 || len(data) != 0 {
		t.Fatalf("missing: %d %q %v", rev, data, err)
	}
	if q := c.read.SingleRowQueryCriteria; q.MaxVersion != 1 || q.PrimaryKey.PrimaryKeys[0].Value != "scope1" {
		t.Fatal("read must select the latest version of the scope")
	}
	c.result.PrimaryKey = *primaryKey("scope1")
	if _, _, err := s.Read(ctx, "scope1"); err == nil {
		t.Fatal("invalid existing record accepted as absent")
	}
	c.result.Columns = []*tablestore.AttributeColumn{{ColumnName: "revision", Value: int64(2)}, {ColumnName: "state", Value: "报告"}}
	if rev, data, err := s.Read(ctx, "scope1"); rev != 2 || string(data) != "报告" || err != nil {
		t.Fatalf("existing: %d %q %v", rev, data, err)
	}
}

func TestConflictPermissionTimeoutAndCanceledContext(t *testing.T) {
	c := &rowClient{failure: &tablestore.OtsError{Code: "OTSConditionCheckFail"}}
	s := Store{client: c, table: "profiles"}
	ctx := context.Background()
	if ok, err := s.CompareAndSwap(ctx, "team", 1, []byte("{}")); ok || err != nil {
		t.Fatalf("condition failure: %t %v", ok, err)
	}
	for _, e := range []error{&tablestore.OtsError{Code: "OTSNoPermission"}, context.DeadlineExceeded} {
		c.failure = e
		if ok, err := s.CompareAndSwap(ctx, "team", 1, []byte("{}")); ok || !errors.Is(err, e) {
			t.Fatalf("service failure: %t %v", ok, err)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	c.write = nil
	if _, err := s.CompareAndSwap(cancelled, "team", 0, []byte("{}")); !errors.Is(err, context.Canceled) || c.write != nil {
		t.Fatalf("canceled request sent: %v", err)
	}
}

func (c *rowClient) BatchGetRow(r *tablestore.BatchGetRowRequest) (*tablestore.BatchGetRowResponse, error) {
	c.batches++
	return c.batch, c.failure
}
func TestBatchReadIncludesAbsentAndRejectsFailedRows(t *testing.T) {
	item := tablestore.RowResult{IsSucceed: true, PrimaryKey: *primaryKey("known"), Columns: []*tablestore.AttributeColumn{{ColumnName: "state", Value: "{}"}, {ColumnName: "revision", Value: int64(1)}}}
	c := &rowClient{batch: &tablestore.BatchGetRowResponse{RowResults: []tablestore.RowResult{item, {IsSucceed: true}}}}
	s := &Store{client: c, table: "table"}
	ctx := context.Background()
	rows, e := s.ReadMany(ctx, []string{"known", "missing", "known"})
	if e != nil || len(rows) != 2 || string(rows["known"].Value) != "{}" || rows["missing"].Revision != 0 || c.batches != 1 {
		t.Fatalf("batch %v %v", rows, e)
	}
	c.batch.RowResults[1].IsSucceed = false
	if _, e := s.ReadMany(ctx, []string{"known", "missing"}); e == nil {
		t.Fatal("partial failure accepted")
	}
}
