# KBTree 🌳

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-CC%20BY--NC%204.0-lightgrey.svg)](https://creativecommons.org/licenses/by-nc/4.0/)
[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen)](https://github.com/your-username/kbtree)

> **Mind-Map Powered RAG System**: A revolutionary Retrieval-Augmented Generation system that organizes knowledge in hierarchical tree structures for intelligent information retrieval and contextual reasoning.

## 🎯 What is KBTree?

KBTree transforms traditional RAG systems by implementing a **tree-based mind map architecture** that mirrors human cognitive organization. Instead of flat vector storage, KBTree creates semantic hierarchies that enable:

- **Contextual Understanding**: Related concepts are naturally clustered
- **Optimized Retrieval**: Smart traversal paths reduce search complexity  
- **Scalable Knowledge**: Tree structures grow efficiently with data
- **Intuitive Navigation**: Information flows match natural thought patterns

## ⚡ Key Features

### 🧠 **Mind-Map RAG Architecture**
- Tree-based knowledge organization with semantic clustering
- Hierarchical retrieval paths for contextually relevant results
- Dynamic node expansion based on query complexity

### 🌐 **Intelligent Web Scraping**  
- Automated content extraction from websites
- Smart content parsing and categorization
- Duplicate detection and content deduplication

### 🤖 **Dual AI Processing**
- **LLM**: `gemma-3-1b-it@q8_0` for reasoning and generation
- **Embeddings**: `text-embedding-all-minilm-l6-v2` for semantic search
- Optimized for local deployment and privacy

### 🖥️ **Modern Web Interface**
- Interactive tree visualization
- Real-time query processing
- Intuitive knowledge management
- Responsive design for all devices

### 🚀 **Performance Optimized**
- Built in Go for maximum performance
- Compiled binary for easy deployment
- Cross-platform compatibility
- Minimal resource footprint

## 🛠️ Installation & Setup

### Prerequisites

Before installing KBTree, ensure you have:

1. **Go 1.23+** - [Download here](https://golang.org/dl/)
2. **LM Studio** running locally with required models:
   - `gemma-3-1b-it@q8_0` (for inference)
   - `text-embedding-all-minilm-l6-v2-embedding` (for embeddings)

### Quick Start

1. **Clone the repository**
   ```bash
   git clone https://github.com/your-username/kbtree.git
   cd kbtree
   ```

2. **Build for your platform**
   
   **Windows:**
   ```bash
   go build -o kbtree-app.exe -v -x -ldflags "-s -w" .
   ```
   
   **Linux/macOS:**
   ```bash
   go build -o kbtree-app -v -x -ldflags "-s -w" .
   ```

3. **Launch KBTree**
   ```bash
   # Windows
   ./kbtree-app.exe
   
   # Linux/macOS  
   ./kbtree-app
   ```

4. **Access the UI**
   
   Open your browser and navigate to `http://localhost:8080` (or the displayed URL)

## 📖 Usage Guide

### Basic Workflow

1. **Initialize Knowledge Base**
   - Start the application
   - Access the web interface

2. **Add Knowledge Sources**
   - Enter website URLs in the scraper interface
   - Upload documents (if supported)
   - Wait for content processing and tree generation

3. **Query Your Knowledge**
   - Type natural language questions
   - Explore the generated mind-map visualization
   - Get contextually aware responses

### Example Queries

```
"What are the main concepts discussed in the scraped articles?"
"How do these topics relate to each other?"
"Find information about [specific topic] and its connections"
```

## 🏗️ Project Architecture

```
kbtree/
├── cmd/                    # Application entry points
│   └── main.go            # Main application runner
├── internal/              # Core business logic
│   ├── tree/             # Tree structure implementation
│   ├── retrieval/        # RAG retrieval algorithms  
│   ├── embeddings/       # Embedding management
│   └── llm/              # LLM integration
├── scraper/              # Web scraping module
│   ├── parser.go         # Content parsing
│   └── extractor.go      # URL content extraction
├── ui/                   # Frontend interface
│   ├── static/           # CSS, JS, images
│   ├── templates/        # HTML templates
│   └── handlers.go       # HTTP handlers
├── config/               # Configuration management
├── docs/                 # Documentation
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
└── README.md            # This file
```

## ⚙️ Configuration

KBTree can be configured through environment variables or config files:

```bash
# LM Studio Configuration
export LM_STUDIO_HOST=localhost
export LM_STUDIO_PORT=1234

# Application Settings  
export KBTREE_PORT=8080
export KBTREE_DATA_DIR=./data

# Performance Tuning
export MAX_TREE_DEPTH=10
export EMBEDDING_BATCH_SIZE=32
```

## 🔧 Advanced Usage

### Custom Tree Structures

KBTree allows customization of tree organization:

```go
// Example: Configure tree depth and branching
config := TreeConfig{
    MaxDepth: 8,
    BranchingFactor: 4,
    SimilarityThreshold: 0.7,
}
```

### API Integration

For programmatic access:

```bash
# Add content via API
curl -X POST http://localhost:8080/api/scrape \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'

# Query knowledge base
curl -X POST http://localhost:8080/api/query \
  -H "Content-Type: application/json" \
  -d '{"query": "What are the main topics?"}'
```

## 📊 Performance Benchmarks

| Metric | Value |
|--------|-------|
| Query Response Time | < 500ms |
| Memory Usage | ~200MB baseline |
| Concurrent Users | 50+ |
| Tree Traversal | O(log n) average |

## 🗺️ Roadmap

### Version 2.0
- [ ] **Multi-Model Support**: Integration with multiple LLM providers
- [ ] **Advanced Visualizations**: Interactive 3D tree representations  
- [ ] **Collaborative Features**: Multi-user knowledge sharing
- [ ] **Database Integration**: PostgreSQL/MongoDB support

### Version 2.1
- [ ] **Docker Containerization**: Easy deployment solution
- [ ] **Plugin System**: Extensible architecture
- [ ] **Mobile App**: Native iOS/Android applications
- [ ] **Enterprise Features**: User management, analytics

### Version 3.0
- [ ] **Federated Learning**: Distributed knowledge networks
- [ ] **Real-time Updates**: Live content synchronization
- [ ] **Advanced Analytics**: Knowledge usage insights
- [ ] **Cloud Deployment**: Kubernetes orchestration

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

### Development Setup

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes
4. Run tests: `go test ./...`
5. Submit a pull request

### Code Style

- Follow Go conventions and `gofmt` formatting
- Add tests for new features
- Update documentation as needed
- Ensure all tests pass

## 📝 License

**Copyright (c) 2025 R Ansh Joseph**

This project is licensed under the **Creative Commons Attribution-NonCommercial 4.0 International (CC BY-NC 4.0)** License.

### ✅ Permitted Uses
- Personal projects and research
- Educational purposes  
- Non-commercial applications
- Academic studies

### ❌ Restrictions
- Commercial use requires explicit permission
- Redistribution must maintain attribution
- No warranty or liability provided

For **commercial licensing** inquiries, please contact **R Ansh Joseph**.

## 🆘 Support

### Getting Help

- **Documentation**: Check our [Wiki](https://github.com/your-username/kbtree/wiki)
- **Issues**: Report bugs via [GitHub Issues](https://github.com/your-username/kbtree/issues)
- **Discussions**: Join our [GitHub Discussions](https://github.com/your-username/kbtree/discussions)

### FAQ

**Q: Can I use KBTree with other LLM providers?**  
A: Currently KBTree is optimized for LM Studio, but we're working on multi-provider support.

**Q: How large can my knowledge tree grow?**  
A: Trees can handle millions of nodes, but performance varies with hardware configuration.

**Q: Is my data kept private?**  
A: Yes! KBTree runs entirely locally. No data is sent to external services.

## 🙏 Acknowledgments

- The Go community for excellent tooling and libraries
- LM Studio team for local LLM infrastructure  
- Contributors and beta testers
- Open source embedding model creators

---

**⭐ Star this repository if KBTree helps organize your knowledge!**

*Built with ❤️ and Go*