package transfer

type ITransferManager interface {
	Start()
	Stop()
	QueueTransfer(localPath string, remotePath string, servers []string)
	GetStatus(key string) *TransferStatus
	GetAllStatuses() map[string]*TransferStatus
}
