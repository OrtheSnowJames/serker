// A tiny C++ program that links against a zlib installed by serker.
// It compresses and decompresses a string and verifies the roundtrip.
#include <zlib.h>
#include <iostream>
#include <string>
#include <vector>

int main() {
    std::cout << "linked zlib version: " << zlibVersion() << "\n";

    std::string input = "serker fetched zlib and a C++ project just linked against it!";
    std::vector<unsigned char> compressed(compressBound(input.size()));
    uLongf compressedLen = compressed.size();

    if (compress(compressed.data(), &compressedLen,
                 reinterpret_cast<const Bytef*>(input.data()), input.size()) != Z_OK) {
        std::cerr << "compress failed\n";
        return 1;
    }
    std::cout << "compressed " << input.size() << " bytes -> " << compressedLen << " bytes\n";

    std::vector<unsigned char> decompressed(input.size());
    uLongf decompressedLen = decompressed.size();
    if (uncompress(decompressed.data(), &decompressedLen,
                   compressed.data(), compressedLen) != Z_OK) {
        std::cerr << "uncompress failed\n";
        return 1;
    }

    std::string roundtrip(reinterpret_cast<char*>(decompressed.data()), decompressedLen);
    std::cout << "roundtrip: " << roundtrip << "\n";
    if (roundtrip != input) {
        std::cout << "FAIL: mismatch\n";
        return 1;
    }
    std::cout << "OK: roundtrip matches\n";
    return 0;
}
