FROM ghcr.io/ggml-org/llama.cpp:server

RUN apt-get update \
    && apt-get install -y \
    && update-ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN curl -L https://curl.se/ca/cacert.pem \
-o /usr/local/share/ca-certificates/cacert.crt \
&& update-ca-certificates

ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt

COPY models models

# CMD ["-m", "models/nvidia/NVIDIA-Nemotron-3.5-Bolt-E4B-4GB/Nemotron-3.5-Bolt-E4B-Q4_K_M.gguf"]