
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

contract FileRegistry {

    // Struktur data setiap versi file
    struct FileRecord {
        bytes32 fileHash;
        address uploader;
        uint256 timestamp;
    }

    // Riwayat versi berdasarkan ID file
    mapping(bytes32 => FileRecord[]) private records;

    // Pemilik awal dokumen
    mapping(bytes32 => address) private fileOwners;

    // Event ketika file pertama kali didaftarkan
    event FileRegistered(
        bytes32 indexed fileId,
        bytes32 fileHash,
        address indexed uploader,
        uint256 timestamp,
        uint256 version
    );

    // Event ketika file diperbarui
    event FileUpdated(
        bytes32 indexed fileId,
        bytes32 oldHash,
        bytes32 newHash,
        address indexed uploader,
        uint256 timestamp,
        uint256 version
    );

    // 1. Mendaftarkan file baru
    function registerFile(
        bytes32 fileId,
        bytes32 fileHash
    ) external {

        require(
            fileId != bytes32(0),
            "Invalid file ID"
        );

        require(
            fileHash != bytes32(0),
            "Invalid file hash"
        );

        require(
            records[fileId].length == 0,
            "File already registered"
        );

        // Menyimpan pemilik awal file
        fileOwners[fileId] = msg.sender;

        // Menyimpan versi pertama
        records[fileId].push(
            FileRecord({
                fileHash: fileHash,
                uploader: msg.sender,
                timestamp: block.timestamp
            })
        );

        emit FileRegistered(
            fileId,
            fileHash,
            msg.sender,
            block.timestamp,
            1
        );
    }

    // 2. Memperbarui file
    function updateFile(
        bytes32 fileId,
        bytes32 newHash
    ) external {

        require(
            records[fileId].length > 0,
            "File not found"
        );

        require(
            fileOwners[fileId] == msg.sender,
            "Not the file owner"
        );

        require(
            newHash != bytes32(0),
            "Invalid file hash"
        );

        uint256 totalVersions = records[fileId].length;

        bytes32 oldHash =
            records[fileId][totalVersions - 1].fileHash;

        require(
            oldHash != newHash,
            "File hash unchanged"
        );

        // Menyimpan versi baru tanpa menghapus versi lama
        records[fileId].push(
            FileRecord({
                fileHash: newHash,
                uploader: msg.sender,
                timestamp: block.timestamp
            })
        );

        uint256 newVersion = records[fileId].length;

        emit FileUpdated(
            fileId,
            oldHash,
            newHash,
            msg.sender,
            block.timestamp,
            newVersion
        );
    }

    // 3. Memverifikasi hash terhadap versi terbaru
    function verifyFile(
        bytes32 fileId,
        bytes32 candidateHash
    ) external view returns (bool) {

        uint256 totalVersions = records[fileId].length;

        if (totalVersions == 0) {
            return false;
        }

        bytes32 latestHash =
            records[fileId][totalVersions - 1].fileHash;

        return latestHash == candidateHash;
    }

    // 4. Mengambil informasi versi terbaru
    function getFileRecord(
        bytes32 fileId
    )
        external
        view
        returns (
            bytes32 fileHash,
            address uploader,
            uint256 timestamp,
            uint256 version
        )
    {
        uint256 totalVersions = records[fileId].length;

        require(
            totalVersions > 0,
            "File not found"
        );

        FileRecord memory latest =
            records[fileId][totalVersions - 1];

        return (
            latest.fileHash,
            latest.uploader,
            latest.timestamp,
            totalVersions
        );
    }

    // 5. Mengambil informasi versi tertentu
    function getFileVersion(
        bytes32 fileId,
        uint256 version
    )
        external
        view
        returns (
            bytes32 fileHash,
            address uploader,
            uint256 timestamp
        )
    {
        require(
            version > 0 && version <= records[fileId].length,
            "Invalid version"
        );

        FileRecord memory record =
            records[fileId][version - 1];

        return (
            record.fileHash,
            record.uploader,
            record.timestamp
        );
    }

    // 6. Menghitung jumlah versi file
    function getVersionCount(
        bytes32 fileId
    )
        external
        view
        returns (uint256)
    {
        return records[fileId].length;
    }

    // Mengambil pemilik awal dokumen
    function getFileOwner(
        bytes32 fileId
    )
        external
        view
        returns (address)
    {
        require(
            records[fileId].length > 0,
            "File not found"
        );

        return fileOwners[fileId];
    }
}
