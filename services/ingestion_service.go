package services

import (
	"kbtree/libs"
	"kbtree/repository"
	"kbtree/utils"
	"log"
)

func getRootNodeID() int {
	return -1
}

func makeGraph(node repository.Node, threshold float32) {
	log.Printf("Building graph for NodeID=%d, Threshold=%f\n", node.ID, threshold)
	conn, err := repository.GetSqlConn()

	if err != nil {
		log.Fatal("Failed to get DB connection:", err)
	}

	embed, err := libs.CallEmbeddingAPI(node.Content)

	if err != nil {
		log.Fatal("Failed to get embeddings:", err)
	}

	embedByte, err := utils.Float32SliceToBytes(embed.Data[0].Embedding)
	if err != nil {
		log.Fatal("Failed to convert embedding to bytes:", err)
	}

	var st libs.Stack[int]
	st.Push(getRootNodeID())

	for !st.IsEmpty() {
		rootID, _ := st.Pop()
		flag := false
		var children []repository.Graph
		conn.Select("id", "embedding", "node_id").Where("child = ?", rootID).Find(&children)

		if len(children) == 0 {
			edge := repository.Graph{
				DocID:     node.DocID,
				NodeID:    node.ID,
				Embedding: embedByte,
				Child:     rootID,
			}
			if err := conn.Create(&edge).Error; err != nil {
				log.Println("Failed to create graph edge:", err)
			} else {
				log.Printf("Created edge NodeID=%d -> Child=%d\n", node.ID, rootID)
			}
			continue
		}

		for _, edge := range children {
			score, _ := libs.CosineSimilarity(edge.GetEmbeding(), embed.Data[0].Embedding)
			if score >= threshold {
				st.Push(edge.ID)
				flag = true
				log.Printf("Pushed child ID=%d to stack, CosineScore=%f\n", edge.ID, score)
			}
		}
		if !flag {
			edge := repository.Graph{
				DocID:     node.DocID,
				NodeID:    node.ID,
				Embedding: embedByte,
				Child:     rootID,
			}
			if err := conn.Create(&edge).Error; err != nil {
				log.Println("Failed to create graph edge:", err)
			} else {
				log.Printf("Created edge NodeID=%d -> Child=%d\n ", node.ID, rootID)
			}
		}
	}
}

func Search(query string, threshold float32) []repository.Node {
	log.Printf("Searching nodes for query='%s' with threshold=%f\n", query, threshold)
	conn, err := repository.GetSqlConn()
	if err != nil {
		log.Fatal("Failed to get DB connection:", err)
	}

	embed, err := libs.CallEmbeddingAPI(query)
	if err != nil {
		log.Fatal("Failed to get embeddings:", err)
	}

	var st libs.Stack[int]
	st.Push(getRootNodeID())

	var ret []repository.Node
	for !st.IsEmpty() {
		rootID, _ := st.Pop()
		var children []repository.Graph
		conn.Select("id", "embedding", "node_id").Where("child = ?", rootID).Find(&children)

		for _, edge := range children {
			score, _ := libs.CosineSimilarity(edge.GetEmbeding(), embed.Data[0].Embedding)
			if score >= threshold {
				var node repository.Node
				if err := conn.First(&node, edge.NodeID).Error; err != nil {
					log.Println("Node not found:", err)
					continue
				}
				ret = append(ret, node)
				st.Push(edge.ID)
				log.Printf("NodeID=%d added to results, pushed EdgeID=%d, CosineScore=%f\n", node.ID, edge.ID, score)
			}
		}
	}
	log.Printf("Search complete, found %d nodes\n", len(ret))
	return ret
}

func AddChunk(docID uint, content string) repository.Node {
	log.Printf("Adding chunk to DocID=%d\n", docID)
	messages := []libs.Message{
		{
			Role: "system",
			Content: `You are a highly accurate summarization assistant. 
Your task is to read the provided user content and return a clear, 
concise, and neutral summary. 

Rules:
- Only output the summary (no explanations, prefaces, or extra text).
- Keep the summary short and informative.
- Do not include your own opinions or commentary.`,
		},
		{
			Role:    "user",
			Content: "CONTENT:\n" + content,
		},
	}

	res, err := libs.CallChatAPI(messages, 0.1, 1024)
	if err != nil {
		log.Fatal("Failed to call ChatAPI:", err)
	}

	chunk := repository.Node{
		DocID:   docID,
		Content: res.Choices[0].Message.Content,
	}

	conn, err := repository.GetSqlConn()
	if err != nil {
		log.Fatal("Failed to get DB connection:", err)
	}

	if err := conn.Create(&chunk).Error; err != nil {
		log.Fatal("Failed to create node chunk:", err)
	}

	log.Printf("Chunk created: NodeID=%d\n", chunk.ID)
	return chunk
}

func AddDocument(title, author, source, tags, content string) repository.Document {
	log.Printf("Adding new document: Title='%s'\n", title)

	doc := repository.Document{
		Title:   title,
		Author:  author,
		Source:  source,
		Tags:    tags,
		Content: content,
	}

	conn, err := repository.GetSqlConn()
	if err != nil {
		log.Fatal("Failed to get DB connection:", err)
	}

	if err := conn.Create(&doc).Error; err != nil {
		log.Fatal("Failed to create document:", err)
	}

	log.Printf("Document created: ID=%d\n", doc.ID)

	chunks := utils.TextSplitter(content, 1024, 0)
	for _, chunk := range chunks {
		node := AddChunk(doc.ID, chunk)
		makeGraph(node, 0.45)
	}

	log.Printf("Document processing complete: ID=%d, Chunks=%d\n", doc.ID, len(chunks))
	return doc
}

func DeleteDocument(id uint) error {
	log.Printf("Deleting document ID=%d\n", id)
	conn, err := repository.GetSqlConn()
	if err != nil {
		return err
	}

	if err := conn.Delete(&repository.Document{}, id).Error; err != nil {
		log.Println("Failed to delete document:", err)
		return err
	}

	if err := conn.Where("doc_id = ?", id).Delete(&repository.Graph{}).Error; err != nil {
		log.Println("Failed to delete graph edges:", err)
		return err
	}

	if err := conn.Where("doc_id = ?", id).Delete(&repository.Node{}).Error; err != nil {
		log.Println("Failed to delete nodes:", err)
		return err
	}

	log.Printf("Document deleted successfully: ID=%d\n", id)
	return nil
}

func ListDocuments() ([]repository.Document, error) {
	log.Println("Fetching all documents")
	conn, err := repository.GetSqlConn()
	if err != nil {
		log.Println("Failed to get DB connection:", err)
		return nil, err
	}

	var docs []repository.Document
	if err := conn.Find(&docs).Error; err != nil {
		log.Println("Failed to fetch documents:", err)
		return nil, err
	}

	log.Printf("Fetched %d documents\n", len(docs))
	return docs, nil
}

func GetDocumentByID(id uint) (*repository.Document, error) {
	log.Printf("Fetching document ID=%d\n", id)
	conn, err := repository.GetSqlConn()
	if err != nil {
		log.Println("Failed to get DB connection:", err)
		return nil, err
	}

	var doc repository.Document
	if err := conn.First(&doc, id).Error; err != nil {
		log.Println("Document not found:", err)
		return nil, err
	}

	log.Printf("Document found: ID=%d, Title='%s'\n", doc.ID, doc.Title)
	return &doc, nil
}
