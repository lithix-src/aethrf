/* Connects to 127.0.0.1:PORT and starts PROGRAM with that connection as its file 3, for net.sh.
 *
 *   inherit PORT PROGRAM ARGUMENTS */
#include <arpa/inet.h>
#include <stdlib.h>
#include <unistd.h>

int main(int argc, char **argv)
{
	if (argc < 3)
		return 1;
	int s = socket(AF_INET, SOCK_STREAM, 0);
	struct sockaddr_in a = {.sin_family = AF_INET, .sin_port = htons((uint16_t) atoi(argv[1])), .sin_addr = {htonl(INADDR_LOOPBACK)}};
	if (s < 0 || connect(s, (struct sockaddr *) &a, sizeof a) || (s != 3 && dup2(s, 3) < 0))
		return 1;
	execv(argv[2], argv + 2);
	return 1;
}
