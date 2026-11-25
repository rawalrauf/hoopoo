#include "confirm/confirm.h"
#include <QCoreApplication>
#include <iostream>

void printUsage() {
    std::cout << "Usage: hoopoo-qt <subcommand> [options]\n\n"
              << "Subcommands:\n"
              << "  confirm    Show confirmation dialog\n"
              << "  input      Show input dialog (future)\n"
              << "  progress   Show progress dialog (future)\n\n"
              << "Examples:\n"
              << "  hoopoo-qt confirm --title \"Keep resolution?\" --message \"Reverting in 10s...\"\n"
              << "  hoopoo-qt confirm --help\n";
}

int main(int argc, char *argv[]) {
    if (argc < 2) {
        printUsage();
        return 1;
    }
    
    QString subcommand = argv[1];
    
    if (subcommand == "confirm") {
        return runConfirmDialog(argc - 1, argv + 1);
    } else if (subcommand == "input") {
        std::cerr << "Input dialog not yet implemented\n";
        return 1;
    } else if (subcommand == "progress") {
        std::cerr << "Progress dialog not yet implemented\n";
        return 1;
    } else if (subcommand == "--help" || subcommand == "-h") {
        printUsage();
        return 0;
    } else {
        std::cerr << "Unknown subcommand: " << subcommand.toStdString() << "\n\n";
        printUsage();
        return 1;
    }
}
