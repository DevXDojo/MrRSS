"""Export the pinned Sentence Transformers WordPiece model for Go inference.

Usage: python export.py MODEL.safetensors TOKENIZER.json OUTPUT.gz
The inputs come from sentence-transformers/static-similarity-mrl-multilingual-v1
at revision b68f412. NumPy is needed only for this export.
"""

import gzip
import json
import struct
import sys
from pathlib import Path

import numpy as np


def export(weights_path, tokenizer_path, output_path):
    tokenizer = json.loads(tokenizer_path.read_text(encoding="utf-8"))
    assert tokenizer["model"]["type"] == "WordPiece"
    vocab = tokenizer["model"]["vocab"]
    words = sorted(vocab, key=vocab.get)
    assert [vocab[word] for word in words] == list(range(len(words)))
    vocabulary = "\n".join(words).encode("utf-8")

    with weights_path.open("rb") as weights:
        header_size = struct.unpack("<Q", weights.read(8))[0]
        header = json.loads(weights.read(header_size))
    tensor = header["embedding.weight"]
    assert tensor["dtype"] == "F32" and tensor["shape"] == [len(words), 1024]
    matrix = np.memmap(
        weights_path, dtype="<f4", mode="r",
        offset=8 + header_size + tensor["data_offsets"][0], shape=tuple(tensor["shape"]),
    )[:, :64].copy()
    scales = np.maximum(np.max(np.abs(matrix), axis=1) / 7, 1e-12)
    quantized = np.rint(matrix / scales[:, None]).astype(np.int8)
    packed = (quantized[:, ::2] & 15) | ((quantized[:, 1::2] & 15) << 4)

    with output_path.open("wb") as raw, gzip.GzipFile(
        filename="", mode="wb", fileobj=raw, mtime=0
    ) as output:
        output.write(struct.pack("<II", len(words), len(vocabulary)))
        output.write(vocabulary)
        output.write(scales.astype("<f4").tobytes())
        output.write(packed.tobytes())


if __name__ == "__main__":
    export(*map(Path, sys.argv[1:]))
