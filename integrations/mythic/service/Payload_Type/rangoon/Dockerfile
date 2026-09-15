FROM golang:1.26-trixie AS builder
ENV PATH="/usr/local/go/bin:${PATH}"

COPY [".docker/requirements.txt", "requirements.txt"]
RUN apt-get -y update && \
    apt-get install --no-install-recommends -y build-essential ca-certificates git make python3 python3-dev python3-pip python3-venv rsync && \
    python3 -m pip wheel --wheel-dir /wheels -r requirements.txt

FROM golang:1.26-trixie
ENV RANGOON_OSXCROSS_ROOT="/opt/osxcross"
ENV PATH="/opt/osxcross/target/bin:/usr/local/go/bin:${PATH}"
ENV LD_LIBRARY_PATH="/opt/osxcross/target/lib:${LD_LIBRARY_PATH}"

COPY --from=builder /wheels /wheels
RUN apt-get -y update && \
    apt-get install --no-install-recommends -y ca-certificates clang make python3 python3-pip && \
    ln -sf /usr/local/go/bin/go /usr/local/bin/go && \
    ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt && \
    python3 -m pip install --break-system-packages --no-cache /wheels/* && \
    rm -rf /var/lib/apt/lists/* /wheels

WORKDIR /Mythic/
COPY ["main.py", "__init__.py", "rabbitmq_config.json", "./"]
COPY ["rangoon", "rangoon"]
COPY [".docker/osxcross", "/opt/osxcross"]

CMD ["python3", "main.py"]
