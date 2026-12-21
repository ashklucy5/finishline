"""Explicit local-only GGUF evaluation bridge.

No model downloads or inference server.
"""

import argparse
import json
import os
from pathlib import Path
import re
import sys


MAX_INPUT = 16 * 1024 * 1024
MAX_OUTPUT = 1024 * 1024


def run():
    parser = argparse.ArgumentParser()

    parser.add_argument(
        "--model",
        required=True,
    )

    parser.add_argument(
        "--threads",
        type=int,
        default=6,
    )

    args = parser.parse_args()

    model = Path(args.model)

    if (
        not model.is_absolute()
        or not model.is_file()
        or model.suffix.lower() != ".gguf"
    ):
        raise ValueError("local GGUF required")

    if not 1 <= args.threads <= 64:
        raise ValueError("invalid thread count")

    raw = sys.stdin.buffer.read(MAX_INPUT + 1)

    if not raw or len(raw) > MAX_INPUT:
        raise ValueError("invalid input size")

    req = json.loads(raw.decode("utf-8"))

    if not isinstance(req, dict) or set(req) != {
        "instructions",
        "request_json",
        "request_digest",
        "max_output_bytes",
    }:
        raise ValueError("invalid envelope")

    if not all(
        isinstance(req[k], str) and req[k]
        for k in (
            "instructions",
            "request_json",
            "request_digest",
        )
    ) or not re.fullmatch(
        r"[0-9a-f]{64}",
        req["request_digest"],
    ):
        raise ValueError("invalid fields")

    limit = req["max_output_bytes"]

    if type(limit) is not int or not 1 <= limit <= MAX_OUTPUT:
        raise ValueError("invalid output limit")

    # Preserve the original stdout pipe for the
    # final JSON only.
    with os.fdopen(os.dup(1), "wb") as protocol_out:

        with open(os.devnull, "wb") as sink:
            os.dup2(sink.fileno(), 1)

        from llama_cpp import Llama

        llm = Llama(
            model_path=str(model),
            n_ctx=8192,
            n_threads=args.threads,
            n_gpu_layers=0,
            seed=42,
            verbose=False,
        )

        try:
            stream = llm.create_chat_completion(
                messages=[
                    {
                        "role": "system",
                        "content": (
                            req["instructions"]
                            + "\nExact request_digest: "
                            + req["request_digest"]
                        ),
                    },
                    {
                        "role": "user",
                        "content": req["request_json"],
                    },
                ],
                response_format={
                    "type": "json_object",
                },
                temperature=0.0,
                max_tokens=2048,
                stream=True,
            )

            out = bytearray()
            finished = False

            for chunk in stream:
                for choice in chunk.get("choices", []):

                    text = choice.get(
                        "delta", {}
                    ).get("content")

                    if text is not None:
                        part = text.encode("utf-8")

                        if len(out) + len(part) > limit:
                            raise ValueError("output limit")

                        out.extend(part)

                    reason = choice.get("finish_reason")

                    if reason is not None:

                        if reason != "stop":
                            raise ValueError(
                                "incomplete generation"
                            )

                        finished = True

            if not finished or not out:
                raise ValueError("incomplete output")

        finally:
            llm.close()

        protocol_out.write(out)
        protocol_out.flush()


if __name__ == "__main__":
    try:
        run()

    except Exception:
        # No objective text, model output or
        # traceback in diagnostics.
        sys.stderr.write(
            "FINISHLINE local inference failed\n"
        )

        sys.exit(1)
