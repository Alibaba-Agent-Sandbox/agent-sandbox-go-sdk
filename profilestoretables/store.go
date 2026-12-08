// Package profilestoretables stores multi-size template records in Alibaba Cloud Tablestore.
package profilestoretables

import (
	"context"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
)

type rows interface {
	BatchGetRow(*tablestore.BatchGetRowRequest) (*tablestore.BatchGetRowResponse, error)
	GetRow(*tablestore.GetRowRequest) (*tablestore.GetRowResponse, error)
	PutRow(*tablestore.PutRowRequest) (*tablestore.PutRowResponse, error)
}

// Store uses a dedicated table with one string primary key named scope and unlimited TTL.
type Store struct {
	client rows
	table  string
}

// New uses the supplied client's credentials, request timeouts and an existing table.
func New(client *tablestore.TableStoreClient, table string) *Store {
	return &Store{client: client, table: table}
}

func primaryKey(scope string) *tablestore.PrimaryKey {
	k := new(tablestore.PrimaryKey)
	k.AddPrimaryKeyColumn("scope", scope)
	return k
}

// Read returns revision zero and an empty state for a scope with no record.
func (s *Store) Read(ctx context.Context, scope string) (int64, []byte, error) {
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}
	response, err := s.client.GetRow(&tablestore.GetRowRequest{
		SingleRowQueryCriteria: &tablestore.SingleRowQueryCriteria{
			TableName: s.table, PrimaryKey: primaryKey(scope),
			ColumnsToGet: []string{"scope", "revision", "state"}, MaxVersion: 1,
		},
	})
	if err != nil {
		return 0, nil, err
	}
	return decode(scope, response.PrimaryKey, response.Columns)
}

func decode(scope string, key tablestore.PrimaryKey, columns []*tablestore.AttributeColumn) (int64, []byte, error) {
	keys := key.PrimaryKeys
	if len(keys) == 0 && len(columns) == 0 {
		return 0, nil, nil
	}
	if len(keys) != 1 || keys[0].ColumnName != "scope" || keys[0].Value != scope {
		return 0, nil, errors.New("tablestore returned a different template profile scope")
	}
	var revision int64
	var value string
	var hasValue bool
	for _, col := range columns {
		switch col.ColumnName {
		case "revision":
			revision, _ = col.Value.(int64)
		case "state":
			value, hasValue = col.Value.(string)
		}
	}
	if revision < 1 || !hasValue || !utf8.ValidString(value) {
		return 0, nil, errors.New("tablestore profile record requires an integer revision and a UTF-8 string state")
	}
	return revision, []byte(value), nil
}

// ReadMany fetches Sandbox origins in batches of up to 100 rows.
func (s *Store) ReadMany(ctx context.Context, scopes []string) (map[string]sandbox.TemplateProfileRow, error) {
	records := make(map[string]sandbox.TemplateProfileRow, len(scopes))
	var unique []string
	for _, scope := range scopes {
		if _, found := records[scope]; !found {
			unique = append(unique, scope)
			records[scope] = sandbox.TemplateProfileRow{}
		}
	}
	for len(unique) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		batch := unique[:min(len(unique), 100)]
		unique = unique[len(batch):]
		q := &tablestore.MultiRowQueryCriteria{TableName: s.table, ColumnsToGet: []string{"scope", "revision", "state"}, MaxVersion: 1}
		for _, scope := range batch {
			q.PrimaryKey = append(q.PrimaryKey, primaryKey(scope))
		}
		req := &tablestore.BatchGetRowRequest{}
		req.AddMultiRowQueryCriteria(q)
		res, err := s.client.BatchGetRow(req)
		if err != nil {
			return nil, err
		}
		rows := res.RowResults
		if len(rows) != len(batch) {
			return nil, errors.New("tablestore returned an incomplete batch of profile records")
		}
		for i, row := range rows {
			if !row.IsSucceed {
				return nil, fmt.Errorf("tablestore BatchGetRow failed: %s", row.Error.Code)
			}
			rev, value, err := decode(batch[i], row.PrimaryKey, row.Columns)
			if err != nil {
				return nil, err
			}
			records[batch[i]] = sandbox.TemplateProfileRow{Revision: rev, Value: value}
		}
	}
	return records, nil
}

// CompareAndSwap writes revision+1 when the row still has the supplied revision.
// Revision zero requires the row to be absent.
func (s *Store) CompareAndSwap(ctx context.Context, scope string, revision int64, value []byte) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if revision < 0 || revision == math.MaxInt64 || !utf8.Valid(value) {
		return false, errors.New("invalid tablestore profile revision or UTF-8 state")
	}
	change := &tablestore.PutRowChange{TableName: s.table, PrimaryKey: primaryKey(scope)}
	change.AddColumn("revision", revision+1)
	change.AddColumn("state", string(value))
	if revision == 0 {
		change.SetCondition(tablestore.RowExistenceExpectation_EXPECT_NOT_EXIST)
	} else {
		change.SetCondition(tablestore.RowExistenceExpectation_EXPECT_EXIST)
		expected := tablestore.NewSingleColumnCondition("revision", tablestore.CT_EQUAL, revision)
		expected.FilterIfMissing = true
		expected.LatestVersionOnly = true
		change.SetColumnCondition(expected)
	}
	_, err := s.client.PutRow(&tablestore.PutRowRequest{PutRowChange: change})
	var apiError *tablestore.OtsError
	if errors.As(err, &apiError) && apiError.Code == "OTSConditionCheckFail" {
		return false, nil
	}
	return err == nil, err
}
