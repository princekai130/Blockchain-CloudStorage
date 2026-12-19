// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package blockchain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// FileRegistryMetaData contains all meta data concerning the FileRegistry contract.
var FileRegistryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"fileHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"uploader\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"version\",\"type\":\"uint256\"}],\"name\":\"FileRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"oldHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"newHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"uploader\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"version\",\"type\":\"uint256\"}],\"name\":\"FileUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"}],\"name\":\"getFileOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"}],\"name\":\"getFileRecord\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"uploader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"version\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"version\",\"type\":\"uint256\"}],\"name\":\"getFileVersion\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"uploader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"}],\"name\":\"getVersionCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"fileHash\",\"type\":\"bytes32\"}],\"name\":\"registerFile\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"newHash\",\"type\":\"bytes32\"}],\"name\":\"updateFile\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"fileId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"candidateHash\",\"type\":\"bytes32\"}],\"name\":\"verifyFile\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// FileRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use FileRegistryMetaData.ABI instead.
var FileRegistryABI = FileRegistryMetaData.ABI

// FileRegistry is an auto generated Go binding around an Ethereum contract.
type FileRegistry struct {
	FileRegistryCaller     // Read-only binding to the contract
	FileRegistryTransactor // Write-only binding to the contract
	FileRegistryFilterer   // Log filterer for contract events
}

// FileRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type FileRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FileRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FileRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FileRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FileRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FileRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FileRegistrySession struct {
	Contract     *FileRegistry     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FileRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FileRegistryCallerSession struct {
	Contract *FileRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// FileRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FileRegistryTransactorSession struct {
	Contract     *FileRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// FileRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type FileRegistryRaw struct {
	Contract *FileRegistry // Generic contract binding to access the raw methods on
}

// FileRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FileRegistryCallerRaw struct {
	Contract *FileRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// FileRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FileRegistryTransactorRaw struct {
	Contract *FileRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFileRegistry creates a new instance of FileRegistry, bound to a specific deployed contract.
func NewFileRegistry(address common.Address, backend bind.ContractBackend) (*FileRegistry, error) {
	contract, err := bindFileRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FileRegistry{FileRegistryCaller: FileRegistryCaller{contract: contract}, FileRegistryTransactor: FileRegistryTransactor{contract: contract}, FileRegistryFilterer: FileRegistryFilterer{contract: contract}}, nil
}

// NewFileRegistryCaller creates a new read-only instance of FileRegistry, bound to a specific deployed contract.
func NewFileRegistryCaller(address common.Address, caller bind.ContractCaller) (*FileRegistryCaller, error) {
	contract, err := bindFileRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FileRegistryCaller{contract: contract}, nil
}

// NewFileRegistryTransactor creates a new write-only instance of FileRegistry, bound to a specific deployed contract.
func NewFileRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*FileRegistryTransactor, error) {
	contract, err := bindFileRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FileRegistryTransactor{contract: contract}, nil
}

// NewFileRegistryFilterer creates a new log filterer instance of FileRegistry, bound to a specific deployed contract.
func NewFileRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*FileRegistryFilterer, error) {
	contract, err := bindFileRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FileRegistryFilterer{contract: contract}, nil
}

// bindFileRegistry binds a generic wrapper to an already deployed contract.
func bindFileRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FileRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FileRegistry *FileRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FileRegistry.Contract.FileRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FileRegistry *FileRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FileRegistry.Contract.FileRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FileRegistry *FileRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FileRegistry.Contract.FileRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FileRegistry *FileRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FileRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FileRegistry *FileRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FileRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FileRegistry *FileRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FileRegistry.Contract.contract.Transact(opts, method, params...)
}

// GetFileOwner is a free data retrieval call binding the contract method 0x1b475ef4.
//
// Solidity: function getFileOwner(bytes32 fileId) view returns(address)
func (_FileRegistry *FileRegistryCaller) GetFileOwner(opts *bind.CallOpts, fileId [32]byte) (common.Address, error) {
	var out []interface{}
	err := _FileRegistry.contract.Call(opts, &out, "getFileOwner", fileId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetFileOwner is a free data retrieval call binding the contract method 0x1b475ef4.
//
// Solidity: function getFileOwner(bytes32 fileId) view returns(address)
func (_FileRegistry *FileRegistrySession) GetFileOwner(fileId [32]byte) (common.Address, error) {
	return _FileRegistry.Contract.GetFileOwner(&_FileRegistry.CallOpts, fileId)
}

// GetFileOwner is a free data retrieval call binding the contract method 0x1b475ef4.
//
// Solidity: function getFileOwner(bytes32 fileId) view returns(address)
func (_FileRegistry *FileRegistryCallerSession) GetFileOwner(fileId [32]byte) (common.Address, error) {
	return _FileRegistry.Contract.GetFileOwner(&_FileRegistry.CallOpts, fileId)
}

// GetFileRecord is a free data retrieval call binding the contract method 0xebe21d63.
//
// Solidity: function getFileRecord(bytes32 fileId) view returns(bytes32 fileHash, address uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryCaller) GetFileRecord(opts *bind.CallOpts, fileId [32]byte) (struct {
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
	Version   *big.Int
}, error) {
	var out []interface{}
	err := _FileRegistry.contract.Call(opts, &out, "getFileRecord", fileId)

	outstruct := new(struct {
		FileHash  [32]byte
		Uploader  common.Address
		Timestamp *big.Int
		Version   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FileHash = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Uploader = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Timestamp = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Version = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFileRecord is a free data retrieval call binding the contract method 0xebe21d63.
//
// Solidity: function getFileRecord(bytes32 fileId) view returns(bytes32 fileHash, address uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistrySession) GetFileRecord(fileId [32]byte) (struct {
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
	Version   *big.Int
}, error) {
	return _FileRegistry.Contract.GetFileRecord(&_FileRegistry.CallOpts, fileId)
}

// GetFileRecord is a free data retrieval call binding the contract method 0xebe21d63.
//
// Solidity: function getFileRecord(bytes32 fileId) view returns(bytes32 fileHash, address uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryCallerSession) GetFileRecord(fileId [32]byte) (struct {
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
	Version   *big.Int
}, error) {
	return _FileRegistry.Contract.GetFileRecord(&_FileRegistry.CallOpts, fileId)
}

// GetFileVersion is a free data retrieval call binding the contract method 0x313b22c1.
//
// Solidity: function getFileVersion(bytes32 fileId, uint256 version) view returns(bytes32 fileHash, address uploader, uint256 timestamp)
func (_FileRegistry *FileRegistryCaller) GetFileVersion(opts *bind.CallOpts, fileId [32]byte, version *big.Int) (struct {
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
}, error) {
	var out []interface{}
	err := _FileRegistry.contract.Call(opts, &out, "getFileVersion", fileId, version)

	outstruct := new(struct {
		FileHash  [32]byte
		Uploader  common.Address
		Timestamp *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FileHash = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Uploader = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Timestamp = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFileVersion is a free data retrieval call binding the contract method 0x313b22c1.
//
// Solidity: function getFileVersion(bytes32 fileId, uint256 version) view returns(bytes32 fileHash, address uploader, uint256 timestamp)
func (_FileRegistry *FileRegistrySession) GetFileVersion(fileId [32]byte, version *big.Int) (struct {
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
}, error) {
	return _FileRegistry.Contract.GetFileVersion(&_FileRegistry.CallOpts, fileId, version)
}

// GetFileVersion is a free data retrieval call binding the contract method 0x313b22c1.
//
// Solidity: function getFileVersion(bytes32 fileId, uint256 version) view returns(bytes32 fileHash, address uploader, uint256 timestamp)
func (_FileRegistry *FileRegistryCallerSession) GetFileVersion(fileId [32]byte, version *big.Int) (struct {
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
}, error) {
	return _FileRegistry.Contract.GetFileVersion(&_FileRegistry.CallOpts, fileId, version)
}

// GetVersionCount is a free data retrieval call binding the contract method 0xde4920f4.
//
// Solidity: function getVersionCount(bytes32 fileId) view returns(uint256)
func (_FileRegistry *FileRegistryCaller) GetVersionCount(opts *bind.CallOpts, fileId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _FileRegistry.contract.Call(opts, &out, "getVersionCount", fileId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVersionCount is a free data retrieval call binding the contract method 0xde4920f4.
//
// Solidity: function getVersionCount(bytes32 fileId) view returns(uint256)
func (_FileRegistry *FileRegistrySession) GetVersionCount(fileId [32]byte) (*big.Int, error) {
	return _FileRegistry.Contract.GetVersionCount(&_FileRegistry.CallOpts, fileId)
}

// GetVersionCount is a free data retrieval call binding the contract method 0xde4920f4.
//
// Solidity: function getVersionCount(bytes32 fileId) view returns(uint256)
func (_FileRegistry *FileRegistryCallerSession) GetVersionCount(fileId [32]byte) (*big.Int, error) {
	return _FileRegistry.Contract.GetVersionCount(&_FileRegistry.CallOpts, fileId)
}

// VerifyFile is a free data retrieval call binding the contract method 0x5c12768f.
//
// Solidity: function verifyFile(bytes32 fileId, bytes32 candidateHash) view returns(bool)
func (_FileRegistry *FileRegistryCaller) VerifyFile(opts *bind.CallOpts, fileId [32]byte, candidateHash [32]byte) (bool, error) {
	var out []interface{}
	err := _FileRegistry.contract.Call(opts, &out, "verifyFile", fileId, candidateHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// VerifyFile is a free data retrieval call binding the contract method 0x5c12768f.
//
// Solidity: function verifyFile(bytes32 fileId, bytes32 candidateHash) view returns(bool)
func (_FileRegistry *FileRegistrySession) VerifyFile(fileId [32]byte, candidateHash [32]byte) (bool, error) {
	return _FileRegistry.Contract.VerifyFile(&_FileRegistry.CallOpts, fileId, candidateHash)
}

// VerifyFile is a free data retrieval call binding the contract method 0x5c12768f.
//
// Solidity: function verifyFile(bytes32 fileId, bytes32 candidateHash) view returns(bool)
func (_FileRegistry *FileRegistryCallerSession) VerifyFile(fileId [32]byte, candidateHash [32]byte) (bool, error) {
	return _FileRegistry.Contract.VerifyFile(&_FileRegistry.CallOpts, fileId, candidateHash)
}

// RegisterFile is a paid mutator transaction binding the contract method 0x1aa9030c.
//
// Solidity: function registerFile(bytes32 fileId, bytes32 fileHash) returns()
func (_FileRegistry *FileRegistryTransactor) RegisterFile(opts *bind.TransactOpts, fileId [32]byte, fileHash [32]byte) (*types.Transaction, error) {
	return _FileRegistry.contract.Transact(opts, "registerFile", fileId, fileHash)
}

// RegisterFile is a paid mutator transaction binding the contract method 0x1aa9030c.
//
// Solidity: function registerFile(bytes32 fileId, bytes32 fileHash) returns()
func (_FileRegistry *FileRegistrySession) RegisterFile(fileId [32]byte, fileHash [32]byte) (*types.Transaction, error) {
	return _FileRegistry.Contract.RegisterFile(&_FileRegistry.TransactOpts, fileId, fileHash)
}

// RegisterFile is a paid mutator transaction binding the contract method 0x1aa9030c.
//
// Solidity: function registerFile(bytes32 fileId, bytes32 fileHash) returns()
func (_FileRegistry *FileRegistryTransactorSession) RegisterFile(fileId [32]byte, fileHash [32]byte) (*types.Transaction, error) {
	return _FileRegistry.Contract.RegisterFile(&_FileRegistry.TransactOpts, fileId, fileHash)
}

// UpdateFile is a paid mutator transaction binding the contract method 0x947efe06.
//
// Solidity: function updateFile(bytes32 fileId, bytes32 newHash) returns()
func (_FileRegistry *FileRegistryTransactor) UpdateFile(opts *bind.TransactOpts, fileId [32]byte, newHash [32]byte) (*types.Transaction, error) {
	return _FileRegistry.contract.Transact(opts, "updateFile", fileId, newHash)
}

// UpdateFile is a paid mutator transaction binding the contract method 0x947efe06.
//
// Solidity: function updateFile(bytes32 fileId, bytes32 newHash) returns()
func (_FileRegistry *FileRegistrySession) UpdateFile(fileId [32]byte, newHash [32]byte) (*types.Transaction, error) {
	return _FileRegistry.Contract.UpdateFile(&_FileRegistry.TransactOpts, fileId, newHash)
}

// UpdateFile is a paid mutator transaction binding the contract method 0x947efe06.
//
// Solidity: function updateFile(bytes32 fileId, bytes32 newHash) returns()
func (_FileRegistry *FileRegistryTransactorSession) UpdateFile(fileId [32]byte, newHash [32]byte) (*types.Transaction, error) {
	return _FileRegistry.Contract.UpdateFile(&_FileRegistry.TransactOpts, fileId, newHash)
}

// FileRegistryFileRegisteredIterator is returned from FilterFileRegistered and is used to iterate over the raw logs and unpacked data for FileRegistered events raised by the FileRegistry contract.
type FileRegistryFileRegisteredIterator struct {
	Event *FileRegistryFileRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *FileRegistryFileRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FileRegistryFileRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(FileRegistryFileRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *FileRegistryFileRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FileRegistryFileRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FileRegistryFileRegistered represents a FileRegistered event raised by the FileRegistry contract.
type FileRegistryFileRegistered struct {
	FileId    [32]byte
	FileHash  [32]byte
	Uploader  common.Address
	Timestamp *big.Int
	Version   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFileRegistered is a free log retrieval operation binding the contract event 0x91afc24c77e8cc8d864cb47678d585ccd2bb101a59ffcab9878da0fbccbde046.
//
// Solidity: event FileRegistered(bytes32 indexed fileId, bytes32 fileHash, address indexed uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryFilterer) FilterFileRegistered(opts *bind.FilterOpts, fileId [][32]byte, uploader []common.Address) (*FileRegistryFileRegisteredIterator, error) {

	var fileIdRule []interface{}
	for _, fileIdItem := range fileId {
		fileIdRule = append(fileIdRule, fileIdItem)
	}

	var uploaderRule []interface{}
	for _, uploaderItem := range uploader {
		uploaderRule = append(uploaderRule, uploaderItem)
	}

	logs, sub, err := _FileRegistry.contract.FilterLogs(opts, "FileRegistered", fileIdRule, uploaderRule)
	if err != nil {
		return nil, err
	}
	return &FileRegistryFileRegisteredIterator{contract: _FileRegistry.contract, event: "FileRegistered", logs: logs, sub: sub}, nil
}

// WatchFileRegistered is a free log subscription operation binding the contract event 0x91afc24c77e8cc8d864cb47678d585ccd2bb101a59ffcab9878da0fbccbde046.
//
// Solidity: event FileRegistered(bytes32 indexed fileId, bytes32 fileHash, address indexed uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryFilterer) WatchFileRegistered(opts *bind.WatchOpts, sink chan<- *FileRegistryFileRegistered, fileId [][32]byte, uploader []common.Address) (event.Subscription, error) {

	var fileIdRule []interface{}
	for _, fileIdItem := range fileId {
		fileIdRule = append(fileIdRule, fileIdItem)
	}

	var uploaderRule []interface{}
	for _, uploaderItem := range uploader {
		uploaderRule = append(uploaderRule, uploaderItem)
	}

	logs, sub, err := _FileRegistry.contract.WatchLogs(opts, "FileRegistered", fileIdRule, uploaderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FileRegistryFileRegistered)
				if err := _FileRegistry.contract.UnpackLog(event, "FileRegistered", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFileRegistered is a log parse operation binding the contract event 0x91afc24c77e8cc8d864cb47678d585ccd2bb101a59ffcab9878da0fbccbde046.
//
// Solidity: event FileRegistered(bytes32 indexed fileId, bytes32 fileHash, address indexed uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryFilterer) ParseFileRegistered(log types.Log) (*FileRegistryFileRegistered, error) {
	event := new(FileRegistryFileRegistered)
	if err := _FileRegistry.contract.UnpackLog(event, "FileRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FileRegistryFileUpdatedIterator is returned from FilterFileUpdated and is used to iterate over the raw logs and unpacked data for FileUpdated events raised by the FileRegistry contract.
type FileRegistryFileUpdatedIterator struct {
	Event *FileRegistryFileUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *FileRegistryFileUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FileRegistryFileUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(FileRegistryFileUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *FileRegistryFileUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FileRegistryFileUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FileRegistryFileUpdated represents a FileUpdated event raised by the FileRegistry contract.
type FileRegistryFileUpdated struct {
	FileId    [32]byte
	OldHash   [32]byte
	NewHash   [32]byte
	Uploader  common.Address
	Timestamp *big.Int
	Version   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFileUpdated is a free log retrieval operation binding the contract event 0xb61435c39dfe12f7da6102bf071c1ef7595e269717da60f0a228f53859b23807.
//
// Solidity: event FileUpdated(bytes32 indexed fileId, bytes32 oldHash, bytes32 newHash, address indexed uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryFilterer) FilterFileUpdated(opts *bind.FilterOpts, fileId [][32]byte, uploader []common.Address) (*FileRegistryFileUpdatedIterator, error) {

	var fileIdRule []interface{}
	for _, fileIdItem := range fileId {
		fileIdRule = append(fileIdRule, fileIdItem)
	}

	var uploaderRule []interface{}
	for _, uploaderItem := range uploader {
		uploaderRule = append(uploaderRule, uploaderItem)
	}

	logs, sub, err := _FileRegistry.contract.FilterLogs(opts, "FileUpdated", fileIdRule, uploaderRule)
	if err != nil {
		return nil, err
	}
	return &FileRegistryFileUpdatedIterator{contract: _FileRegistry.contract, event: "FileUpdated", logs: logs, sub: sub}, nil
}

// WatchFileUpdated is a free log subscription operation binding the contract event 0xb61435c39dfe12f7da6102bf071c1ef7595e269717da60f0a228f53859b23807.
//
// Solidity: event FileUpdated(bytes32 indexed fileId, bytes32 oldHash, bytes32 newHash, address indexed uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryFilterer) WatchFileUpdated(opts *bind.WatchOpts, sink chan<- *FileRegistryFileUpdated, fileId [][32]byte, uploader []common.Address) (event.Subscription, error) {

	var fileIdRule []interface{}
	for _, fileIdItem := range fileId {
		fileIdRule = append(fileIdRule, fileIdItem)
	}

	var uploaderRule []interface{}
	for _, uploaderItem := range uploader {
		uploaderRule = append(uploaderRule, uploaderItem)
	}

	logs, sub, err := _FileRegistry.contract.WatchLogs(opts, "FileUpdated", fileIdRule, uploaderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FileRegistryFileUpdated)
				if err := _FileRegistry.contract.UnpackLog(event, "FileUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFileUpdated is a log parse operation binding the contract event 0xb61435c39dfe12f7da6102bf071c1ef7595e269717da60f0a228f53859b23807.
//
// Solidity: event FileUpdated(bytes32 indexed fileId, bytes32 oldHash, bytes32 newHash, address indexed uploader, uint256 timestamp, uint256 version)
func (_FileRegistry *FileRegistryFilterer) ParseFileUpdated(log types.Log) (*FileRegistryFileUpdated, error) {
	event := new(FileRegistryFileUpdated)
	if err := _FileRegistry.contract.UnpackLog(event, "FileUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
