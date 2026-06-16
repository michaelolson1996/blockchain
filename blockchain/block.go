package blockchain

import (
  "log"

		"github.com/dgraph-io/badger/v4"
)

// request adding merkleroot once hashing is set up.

var (
  LatestKey = []byte("latest")
)

type BlockHeader struct {
  Height    uint64
  Timestamp uint64
  PrevHash  [32]byte
}

type Block struct {
  Header       BlockHeader
  Transactions []Transaction
}

type Blockchain struct {
  db *badger.DB
}

func GenesisBlock() Block
func (h* Block) Hash() [32]byte

func (h *BlockHeader) Serialize() []byte {
  buf := make([]byte, 48)

  binary.BigEndian.PutUint64(
    buf[0:8],
    h.Height,
  )

  binary.BigEndian.PutUint64(
    buf[8:16],
    h.Timestamp,
  )

  copy(
    buf[16:48],
    h.PrevHash[:],
  )

  return buf
}

func (b *Block) Hash() [32]byte {
  return CalculateHash(
    b.Header.Serialize(),
  )
}

func OpenDatabase(path string) (*badger.DB, error) {
  opts := badger.DefaultOptions(path)

		return badger.Open(opts)
}

func NewBlockchain(path string) (*Blockchain, error) {
  db, err := OpenDatabase(path)
		if err != nil {
			 return nil, err
		}	

		bc := &Blockchain{
			 db: db,
		}

		if err := bc.initialize(); err != nil {
    db.Close()
				return nil, err
		}
}

func GenesisBlock() Block {
 	return Block{
 		 Header: BlockHeader{
 				 Height: 0,
 					Timestamp: 1735689600,
 					PrevHash: [32]byte{},
 			},
 			Transactions: nil,
 	}
}

func (bc *Blockchain) hasGenesis() bool {
	 err := bc.db.View(func(txn *badger.Txn) error {
			 _, err := txn.Get(LatestKey)
				return err
		})

		return err == nil
}

func (bc *Blockchain) initialize() error {
	 if bc.hasGenesis() {
			 return nil
		}

		genesis := GenesisBlock()

		if err := bc.StoreBlock(genesis); err != nil {
			 return err
		}

		return bc.SetLatest(
			 genesis.Hash(),
		)
}

func (bc *Blockchain) StoreBlock(block Block) error {
  hash := block.Hash()

		return bc.db.Update(func(txn *badger.Txn) error {
    return txn.Set(
					 hash[:],
						block.Serialize(),
				)
		})
}

func (bc *Blockchain) SetLatest(hash [32]byte) error {
	 return bc.db.Update(func(txn *badger.Txn) error {
			 return txn.Set(
					 LatestKey,
						hash[:],
				)
		})
}
