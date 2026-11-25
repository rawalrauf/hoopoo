#include "commands.h"
#include <cstring>
#include <iostream>

void printUsage() {
  std::cout << "Usage: hoopoo-qt <command> [options]\n\n"
            << "Available commands:\n";
  
  // Print all available commands from the registry
  for (const Command* cmd = COMMANDS; cmd->name != nullptr; ++cmd) {
    std::cout << "  " << cmd->name;
    
    // Pad to align descriptions
    int padding = 20 - strlen(cmd->name);
    for (int i = 0; i < padding; ++i) std::cout << " ";
    
    std::cout << cmd->description << "\n";
  }
  
  std::cout << "\nExamples:\n"
            << "  hoopoo-qt confirm --title \"Keep resolution?\" --message \"Reverting in 10s...\"\n"
            << "  hoopoo-qt confirm --help\n";
}

int main(int argc, char *argv[]) {
  if (argc < 2) {
    printUsage();
    return 1;
  }
  
  const char* command = argv[1];
  
  // Handle help flags
  if (strcmp(command, "--help") == 0 || strcmp(command, "-h") == 0) {
    printUsage();
    return 0;
  }
  
  // Dispatch to the right command handler
  for (const Command* cmd = COMMANDS; cmd->name != nullptr; ++cmd) {
    if (strcmp(command, cmd->name) == 0) {
      return cmd->handler(argc - 1, argv + 1);
    }
  }
  
  // Command not found
  std::cerr << "Unknown command: " << command << "\n\n";
  printUsage();
  return 1;
}
