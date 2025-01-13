import csv
import json
import sys
from Bio import Phylo
import typer


def main():
    tree = Phylo.read(sys.stdin, "newick")
    tree.root_at_midpoint()
    with open("names.txt", "r") as names_fh:
        reader = csv.reader(names_fh)
        names_map = {row[1]: row[0] for row in reader}
    for leaf in tree.get_terminals():
        leaf.name = names_map[leaf.name]
    print(json.dumps({"newick": tree.format("newick" )}).replace("\\n", ""))


if __name__ == "__main__":
    typer.run(main)