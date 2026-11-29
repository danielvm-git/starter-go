package store

import (
	"reflect"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	src := `-- comentário
CREATE TABLE a (
  id INT
);

INSERT INTO a VALUES (1),
  (2);
SELECT 1`
	got := SplitStatements(src)
	want := []string{
		"CREATE TABLE a (\n  id INT\n)",
		"INSERT INTO a VALUES (1),\n  (2)",
		"SELECT 1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SplitStatements:\n got %q\nwant %q", got, want)
	}
}
