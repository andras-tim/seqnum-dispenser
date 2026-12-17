FROM python:3.14-slim AS build
WORKDIR /src
COPY pyproject.toml README.md ./
COPY src ./src
RUN pip install --no-cache-dir build && python -m build --wheel --outdir /dist

FROM python:3.14-slim
RUN useradd --system --uid 10001 --home-dir /data --shell /usr/sbin/nologin seqnum \
    && install -d -o seqnum -g seqnum /data
COPY --from=build /dist/*.whl /tmp/
RUN pip install --no-cache-dir /tmp/*.whl && rm /tmp/*.whl
USER seqnum
VOLUME /data
EXPOSE 8000
ENV SEQNUM_DB=/data/seqnum.sqlite3
HEALTHCHECK --interval=30s --timeout=5s CMD ["python", "-c", "import os,urllib.request; urllib.request.urlopen('http://127.0.0.1:8000' + os.environ.get('SEQNUM_ROOT_PATH', '').rstrip('/') + '/api/health', timeout=4)"]
ENTRYPOINT ["seqnum-server"]
CMD ["serve"]
