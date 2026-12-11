"""
docstring
"""

import os
from dotenv import load_dotenv
from llama_cloud import LlamaCloud

from llama_index.core import SimpleDirectoryReader
from llama_index.core.node_parser import SimpleNodeParser
from llama_index.core.node_parser.text import TokenTextSplitter
# from llama_index.readers.file import PDFReader

load_dotenv()

OUTPUT = "foo.md"

client = LlamaCloud()
parser = SimpleNodeParser()
char_splitter = TokenTextSplitter(
    chunk_size=300,
    chunk_overlap=100,
)

# file_extractor = {
#     ".pdf": PDFReader(),
# }

documents = SimpleDirectoryReader(os.getenv("DOCUMENT_DIR")).load_data()
nodes = parser.get_nodes_from_documents(documents)
chunks = char_splitter.split_text()

# file = client.files.create(file="l7am_m.l.-sbornik-zadach-po-algebre.pdf", purpose="parse")
# result = client.parsing.parse(
#     file_id=file.id,
#     tier="agentic",
#     version="latest",
#     expand=["markdown"],
# )

# with open(OUTPUT, "w", encoding="utf-8") as f:
#     for page in result.markdown.pages:
#         f.write(page.markdown)
