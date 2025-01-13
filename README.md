# cgMLST profile tree building

This module creates a NJ tree from a set of cgMLST profiles, using the same distance scoring method as the cgMLST 
clustering module.

## Usage

```
zcat test_example/listeria_test_input.gz | docker run -i registry.gitlab.com/cgps/pathogenwatch-tasks/cgmlst-tree:1
```

## Inputs

This takes documents of two types
1. Request - always 1
2. Profiles - more than one and depends on the request

See the [test_example](test_example) folder for examples of the format. The files will need decompressing first.

All inputs are encoded in JSON.

The request lists the STs which we would like to cluster together along with the corresponding genome name (CSV format).

Profiles are just the analysis documents from the cgMLST tasks.  They may be supplied in any order.

## Outputs

It outputs
1. Progress events - normally more than one
2. A newick tree

All outputs are encoded in JSON 

Progress events are periodically sent and give an estimate of the progress as a percentage.
