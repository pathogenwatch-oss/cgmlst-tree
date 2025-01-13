package main

import (
	"bytes"
	"github.com/andreyvit/diff"
	"testing"
)

func Test_writeSymmetrical(t *testing.T) {
	type args struct {
		distances *[]int
		STs       []CgmlstSt
		StToId    map[string][]string
	}
	tests := []struct {
		name           string
		args           args
		wantWriter     string
		wantNameWriter string
		wantErr        bool
	}{
		{
			name: "Test writeSymmetrical",
			args: args{distances: &[]int{1, 2, 1, 3, 2, 1, 4, 3, 2, 1}, STs: []string{"0", "1", "2", "3", "4"}, StToId: map[string][]string{"0": {"0"}, "1": {"1"}, "2": {"2"}, "3": {"3"}, "4": {"4"}}},
			wantWriter: `    5
         0 0.000000 1.000000 2.000000 3.000000 4.000000
         1 1.000000 0.000000 1.000000 2.000000 3.000000
         2 2.000000 1.000000 0.000000 1.000000 2.000000
         3 3.000000 2.000000 1.000000 0.000000 1.000000
         4 4.000000 3.000000 2.000000 1.000000 0.000000
`,
			wantNameWriter: "0,0\n1,1\n2,2\n3,3\n4,4\n",
			wantErr:        false,
		},
		{
			name: "Test non-redundant symmetrical",
			args: args{distances: &[]int{1, 2, 1, 3, 2, 1, 4, 3, 2, 1}, STs: []string{"0", "1", "2", "3", "4"}, StToId: map[string][]string{"0": {"0"}, "1": {"1"}, "2": {"2"}, "3": {"3"}, "4": {"4", "5"}}},
			wantWriter: `    6
         0 0.000000 1.000000 2.000000 3.000000 4.000000 4.000000
         1 1.000000 0.000000 1.000000 2.000000 3.000000 3.000000
         2 2.000000 1.000000 0.000000 1.000000 2.000000 2.000000
         3 3.000000 2.000000 1.000000 0.000000 1.000000 1.000000
         4 4.000000 3.000000 2.000000 1.000000 0.000000 0.000000
         5 4.000000 3.000000 2.000000 1.000000 0.000000 0.000000
`,
			wantNameWriter: "0,0\n1,1\n2,2\n3,3\n4,4\n5,5\n",
			wantErr:        false,
		},
		{
			name: "Test complex non-redundant symmetrical",
			args: args{distances: &[]int{1, 2, 1, 3, 2, 1, 4, 3, 2, 1}, STs: []string{"0", "1", "2", "3", "4"}, StToId: map[string][]string{"0": {"a", "b", "c"}, "1": {"d"}, "2": {"e", "f"}, "3": {"g"}, "4": {"h"}}},
			wantWriter: `    8
         0 0.000000 0.000000 0.000000 1.000000 2.000000 2.000000 3.000000 4.000000
         1 0.000000 0.000000 0.000000 1.000000 2.000000 2.000000 3.000000 4.000000
         2 0.000000 0.000000 0.000000 1.000000 2.000000 2.000000 3.000000 4.000000
         3 1.000000 1.000000 1.000000 0.000000 1.000000 1.000000 2.000000 3.000000
         4 2.000000 2.000000 2.000000 1.000000 0.000000 0.000000 1.000000 2.000000
         5 2.000000 2.000000 2.000000 1.000000 0.000000 0.000000 1.000000 2.000000
         6 3.000000 3.000000 3.000000 2.000000 1.000000 1.000000 0.000000 1.000000
         7 4.000000 4.000000 4.000000 3.000000 2.000000 2.000000 1.000000 0.000000
`,
			wantNameWriter: "a,0\nb,1\nc,2\nd,3\ne,4\nf,5\ng,6\nh,7\n",
			wantErr:        false,
		},
		{
			name: "Test writeSymmetrical size error",
			args: args{distances: &[]int{1, 2, 1, 3, 2, 1, 4, 3, 2, 1}, STs: []string{"0", "1", "2", "3"}, StToId: map[string][]string{"0": {"0"}, "1": {"1"}, "2": {"2"}, "3": {"3"}}},
			wantWriter: `    5
         0 0.000000 1.000000 2.000000 3.000000 4.000000
         1 1.000000 0.000000 1.000000 2.000000 3.000000
         2 2.000000 1.000000 0.000000 1.000000 2.000000
         3 3.000000 2.000000 1.000000 0.000000 1.000000
         4 4.000000 3.000000 2.000000 1.000000 0.000000
`,
			wantNameWriter: "",
			wantErr:        true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := &bytes.Buffer{}
			nameWriter := &bytes.Buffer{}
			err := writeSymmetrical(tt.args.distances, tt.args.STs, tt.args.StToId, writer, nameWriter)
			if (err != nil) != tt.wantErr {
				t.Errorf("writeSymmetrical() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotWriter := writer.String(); err == nil && gotWriter != tt.wantWriter {
				t.Errorf("writeSymmetrical() gotWriter = \n%v, want \n%v\nlengths %v %v\nDiff:\n%v", gotWriter, tt.wantWriter, len(gotWriter), len(tt.wantWriter), diff.CharacterDiff(gotWriter, tt.wantWriter))
				return
			}
		})
	}
}
