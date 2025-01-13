import csv
import json
import sys
from pathlib import Path
from typing import Annotated, Any

import typer

app = typer.Typer()


@app.command()
def to_stream(
    input_files: Annotated[
        Path,
        typer.Argument(
            help="Path to the directory containing cgMLST JSON profiles",
            exists=True,
            dir_okay=True,
            file_okay=False,
        ),

    ],
    sample_size: int = sys.maxsize,
) -> None:
    """
    Converts a directory of cgMLST JSON profiles into a stream of JSON profiles and a JSON list mapping ST to ID for
    input into cgmlst-tree.
    :param input_files:
    :param sample_size:
    :return:
    """
    profiles = []
    records = []
    with open("st_to_id_map.csv", "w") as st_map_file:
        writer = csv.writer(st_map_file)
        for count, profile_file in enumerate(input_files.glob("*.json")):
            full_profile = json.load(profile_file.open())
            profiles.append(
                json.dumps({"ST": full_profile["st"], "Matches": full_profile["code"].split("_")})
            )
            name = profile_file.stem.replace(".cgmlst", "")
            records.append({
                "ST": full_profile["st"],
                "Id": name,
            })
            writer.writerow([name, full_profile["st"]])
            if count >= sample_size:
                break

    print("\n".join(profiles), end="")
    print(json.dumps({"Genomes": records}), file=sys.stderr)

if __name__ == "__main__":
    app()
