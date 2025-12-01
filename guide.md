# Build Your Own Redis: Complete Implementation Guide

## Introduction

This guide will walk you through building a Redis server from scratch, implementing all 97 stages of functionality. You'll learn about TCP servers, the Redis protocol, data structures, replication, persistence, and much more.

**What you'll build:** A functional Redis server capable of handling basic commands, managing complex data structures, implementing replication, persistence, pub/sub messaging, and authentication.

**What you'll learn:** TCP networking, protocol design, in-memory data structures, concurrent programming, database persistence, distributed systems concepts.

---

## Stage 1: Bind to a Port

### Objective

Create a TCP server that binds to port 6379 (Redis default port).

### What to do

1. Create a TCP socket
2. Bind it to `localhost:6379`
3. Listen for incoming connections
4. Keep the server running

### Expected outcome

- Server starts without errors
- Can establish a connection using `telnet localhost 6379` or `redis-cli`
- Server accepts the connection but doesn't respond yet

### Implementation hints

```python
# Python example structure
import socket

server_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
server_socket.bind(("localhost", 6379))
server_socket.listen(5)
```

---

## Stage 2: Respond to PING

### Objective

Respond to the PING command with +PONG\r\n

### What to do

1. Accept an incoming connection
2. Read data from the client
3. Parse the Redis protocol message
4. Respond with the RESP (Redis Serialization Protocol) format: `+PONG\r\n`

### Expected outcome

```bash
$ redis-cli PING
PONG
```

### Implementation hints

- Redis uses RESP protocol
- Simple strings start with `+`
- Messages end with `\r\n` (CRLF)
- PING command comes as: `*1\r\n$4\r\nPING\r\n`

---

## Stage 3: Respond to Multiple PINGs

### Objective

Handle multiple PING commands on the same connection.

### What to do

1. Keep the connection alive after responding
2. Loop to read multiple commands
3. Respond to each PING individually

### Expected outcome

```bash
$ redis-cli PING
PONG
$ redis-cli PING
PONG
$ redis-cli PING
PONG
```

### Implementation hints

- Don't close the connection after first response
- Use a loop to continuously read from the socket
- Handle connection closure gracefully

---

## Stage 4: Handle Concurrent Clients

**Difficulty: Medium**

### Objective

Handle multiple clients connecting simultaneously.

### What to do

1. Implement multi-threading or async I/O
2. Create a new thread/task for each client connection
3. Ensure each client can send commands independently

### Expected outcome

- Multiple `redis-cli` instances can connect simultaneously
- Each client receives responses to their own commands
- No blocking between clients

### Implementation hints

```python
# Threading approach
import threading

while True:
    client_socket, addr = server_socket.accept()
    client_thread = threading.Thread(target=handle_client, args=(client_socket,))
    client_thread.start()
```

---

## Stage 5: Implement the ECHO Command

**Difficulty: Medium**

### Objective

Implement the ECHO command that returns the argument sent to it.

### What to do

1. Parse the ECHO command from RESP format
2. Extract the argument
3. Return it as a bulk string: `$<length>\r\n<string>\r\n`

### Expected outcome

```bash
$ redis-cli ECHO "Hello World"
"Hello World"
```

### Implementation hints

- ECHO command format: `*2\r\n$4\r\nECHO\r\n$5\r\nHello\r\n`
- Bulk strings use `$` prefix
- Include length before the string content

---

## Stage 6: Implement the SET & GET Commands

**Difficulty: Medium**

### Objective

Store and retrieve key-value pairs.

### What to do

1. Create an in-memory data store (dictionary/hashmap)
2. Implement SET command to store values
3. Implement GET command to retrieve values
4. Handle non-existent keys (return null bulk string: `$-1\r\n`)

### Expected outcome

```bash
$ redis-cli SET key value
OK
$ redis-cli GET key
"value"
$ redis-cli GET nonexistent
(nil)
```

### Implementation hints

- Use a dictionary: `data_store = {}`
- SET returns simple string: `+OK\r\n`
- GET returns bulk string or null bulk string

---

## Stage 7: Expiry

**Difficulty: Medium**

### Objective

Implement key expiration with the PX option (milliseconds).

### What to do

1. Store expiration timestamps with keys
2. Implement SET command with PX flag: `SET key value PX milliseconds`
3. Check expiration before returning values in GET
4. Delete expired keys

### Expected outcome

```bash
$ redis-cli SET key value PX 100
OK
$ redis-cli GET key
"value"
# Wait 100ms
$ redis-cli GET key
(nil)
```

### Implementation hints

- Store: `{key: (value, expiry_timestamp)}`
- Use `time.time() * 1000` for current time in milliseconds
- Check if `current_time > expiry_time` before returning

---

## Lists Section

## Stage 8: Create a List

**Difficulty: Easy**

### Objective

Implement the LPUSH command to create a list.

### What to do

1. Support list data structure (separate from strings)
2. Implement LPUSH to add elements to the left of a list
3. Create the list if it doesn't exist
4. Return the length of the list after insertion

### Expected outcome

```bash
$ redis-cli LPUSH mylist "world"
(integer) 1
$ redis-cli LPUSH mylist "hello"
(integer) 2
```

### Implementation hints

- Use a list or deque data structure
- LPUSH prepends elements
- Return integer: `:<number>\r\n`

---

## Stage 9: Append an Element

**Difficulty: Easy**

### Objective

Implement RPUSH to append elements to the right.

### What to do

1. Implement RPUSH command
2. Add elements to the right end of the list
3. Return the new length

### Expected outcome

```bash
$ redis-cli RPUSH mylist "element"
(integer) 1
```

---

## Stage 10: Append Multiple Elements

**Difficulty: Easy**

### Objective

Support adding multiple elements in one RPUSH command.

### What to do

1. Modify RPUSH to accept multiple arguments
2. Append all elements in order
3. Return final length

### Expected outcome

```bash
$ redis-cli RPUSH mylist "a" "b" "c"
(integer) 3
```

---

## Stage 11: List Elements (Positive Indexes)

**Difficulty: Easy**

### Objective

Implement LRANGE with positive indexes.

### What to do

1. Implement LRANGE command
2. Return elements from start to stop index (inclusive)
3. Use 0-based indexing

### Expected outcome

```bash
$ redis-cli LRANGE mylist 0 2
1) "a"
2) "b"
3) "c"
```

### Implementation hints

- Return array: `*<count>\r\n$<len1>\r\n<elem1>\r\n...`

---

## Stage 12: List Elements (Negative Indexes)

**Difficulty: Easy**

### Objective

Support negative indexes in LRANGE.

### What to do

1. Handle negative indexes (-1 is last element, -2 is second-to-last, etc.)
2. Convert negative indexes to positive equivalents

### Expected outcome

```bash
$ redis-cli LRANGE mylist 0 -1  # All elements
$ redis-cli LRANGE mylist -2 -1  # Last two elements
```

---

## Stage 13: Prepend Elements

**Difficulty: Easy**

### Objective

Support multiple elements in LPUSH.

### What to do

1. Modify LPUSH to accept multiple arguments
2. Prepend elements in order (rightmost argument becomes head)

### Expected outcome

```bash
$ redis-cli LPUSH mylist "a" "b" "c"
(integer) 3
# List is now: ["c", "b", "a"]
```

---

## Stage 14: Query List Length

**Difficulty: Easy**

### Objective

Implement LLEN command.

### What to do

1. Return the length of a list
2. Return 0 for non-existent keys

### Expected outcome

```bash
$ redis-cli LLEN mylist
(integer) 5
```

---

## Stage 15: Remove an Element

**Difficulty: Easy**

### Objective

Implement LPOP to remove and return the leftmost element.

### What to do

1. Remove the first element from the list
2. Return it as a bulk string
3. Return nil for empty lists

### Expected outcome

```bash
$ redis-cli LPOP mylist
"first_element"
```

---

## Stage 16: Remove Multiple Elements

**Difficulty: Easy**

### Objective

Support count argument in LPOP.

### What to do

1. LPOP can take a count argument
2. Return multiple elements as an array
3. Handle cases where count > list length

### Expected outcome

```bash
$ redis-cli LPOP mylist 2
1) "elem1"
2) "elem2"
```

---

## Stage 17: Blocking Retrieval

**Difficulty: Medium**

### Objective

Implement BLPOP for blocking list operations.

### What to do

1. Implement BLPOP command
2. Block until an element is available or timeout
3. Support multiple keys (check in order)
4. Return key and value when element is available

### Expected outcome

```bash
$ redis-cli BLPOP mylist 5  # Blocks for 5 seconds
1) "mylist"
2) "element"
```

### Implementation hints

- Use threading conditions or async await
- Return nil after timeout
- Check keys in the order provided

---

## Stage 18: Blocking Retrieval with Timeout

**Difficulty: Medium**

### Objective

Handle timeout parameter correctly in BLPOP.

### What to do

1. Implement timeout logic
2. Return nil if timeout expires
3. Support timeout=0 for infinite blocking

### Expected outcome

```bash
$ redis-cli BLPOP mylist 0  # Waits forever
$ redis-cli BLPOP mylist 1  # Waits 1 second
(nil)
```

---

## Streams Section

## Stage 19: The TYPE Command

**Difficulty: Easy**

### Objective

Implement TYPE command to identify data type.

### What to do

1. Return the type of value stored at a key
2. Return "none" for non-existent keys
3. Support types: string, list, stream, set, zset, hash

### Expected outcome

```bash
$ redis-cli TYPE mykey
string
$ redis-cli TYPE mylist
list
```

---

## Stage 20: Create a Stream

**Difficulty: Medium**

### Objective

Implement XADD command to create streams.

### What to do

1. Implement stream data structure
2. XADD adds entries with unique IDs
3. ID format: `<millisecondsTime>-<sequenceNumber>`
4. Auto-generate IDs when using `*`

### Expected outcome

```bash
$ redis-cli XADD mystream * field1 value1
"1234567890000-0"
```

### Implementation hints

- Stream entry: `{id: {field: value, ...}}`
- IDs must be monotonically increasing

---

## Stage 21: Validating Entry IDs

**Difficulty: Easy**

### Objective

Validate that entry IDs are greater than previous IDs.

### What to do

1. Check that new ID > last ID in stream
2. Return error if ID is not greater
3. Handle special case: `0-0` is invalid as first entry

### Expected outcome

```bash
$ redis-cli XADD mystream 0-1 field value
OK
$ redis-cli XADD mystream 0-1 field value
(error) ERR The ID specified in XADD is equal or smaller than the target stream top item
```

---

## Stage 22: Partially Auto-Generated IDs

**Difficulty: Medium**

### Objective

Support partial ID generation (e.g., `1234567890000-*`).

### What to do

1. When sequence number is `*`, auto-generate it
2. Ensure it's greater than previous sequence for same timestamp
3. Start at 0 for new timestamps

### Expected outcome

```bash
$ redis-cli XADD mystream 1526919030474-* field value
"1526919030474-0"
```

---

## Stage 23: Fully Auto-Generated IDs

**Difficulty: Medium**

### Objective

Support fully automatic ID generation with `*`.

### What to do

1. Generate both timestamp and sequence number
2. Use current time in milliseconds
3. Handle multiple entries in same millisecond

### Expected outcome

```bash
$ redis-cli XADD mystream * field value
"1638329600000-0"
```

---

## Stage 24: Query Entries from Stream

**Difficulty: Medium**

### Objective

Implement XRANGE command.

### What to do

1. Return entries between start and end IDs (inclusive)
2. Support exact ID matches
3. Return entries in order

### Expected outcome

```bash
$ redis-cli XRANGE mystream 1526985054069-0 1526985054079-0
1) 1) "1526985054069-0"
   2) 1) "field1"
      2) "value1"
```

### Implementation hints

- Return array of [ID, [field, value, ...]]

---

## Stage 25: Query with -

**Difficulty: Easy**

### Objective

Support `-` as minimum ID in XRANGE.

### What to do

1. `-` represents the smallest possible ID
2. Use it as the start parameter

### Expected outcome

```bash
$ redis-cli XRANGE mystream - +
# Returns all entries
```

---

## Stage 26: Query with +

**Difficulty: Easy**

### Objective

Support `+` as maximum ID in XRANGE.

### What to do

1. `+` represents the largest possible ID
2. Use it as the end parameter

---

## Stage 27: Query Single Stream Using XREAD

**Difficulty: Medium**

### Objective

Implement XREAD command for streams.

### What to do

1. Read entries from a stream after a given ID
2. Syntax: `XREAD STREAMS streamname ID`
3. Return entries newer than the specified ID

### Expected outcome

```bash
$ redis-cli XREAD STREAMS mystream 0-0
1) 1) "mystream"
   2) 1) 1) "1526985054069-0"
         2) 1) "field"
            2) "value"
```

---

## Stage 28: Query Multiple Streams Using XREAD

**Difficulty: Medium**

### Objective

Support reading from multiple streams simultaneously.

### What to do

1. Accept multiple stream names and IDs
2. Return results for all streams
3. Maintain order of requested streams

### Expected outcome

```bash
$ redis-cli XREAD STREAMS stream1 stream2 0-0 0-0
1) 1) "stream1"
   2) ...
2) 1) "stream2"
   2) ...
```

---

## Stage 29: Blocking Reads

**Difficulty: Hard**

### Objective

Implement XREAD with BLOCK option.

### What to do

1. Support `XREAD BLOCK milliseconds STREAMS ...`
2. Block until new entries arrive or timeout
3. Return immediately if entries already exist

### Expected outcome

```bash
$ redis-cli XREAD BLOCK 1000 STREAMS mystream $
# Blocks for 1 second waiting for new entries
```

### Implementation hints

- Use threading/async for blocking
- Wake up when new XADD occurs

---

## Stage 30: Blocking Reads Without Timeout

**Difficulty: Medium**

### Objective

Support BLOCK 0 for infinite waiting.

### What to do

1. Handle BLOCK 0 as infinite timeout
2. Only return when new data arrives

---

## Stage 31: Blocking Reads Using $

**Difficulty: Easy**

### Objective

Support `$` as special ID meaning "wait for new entries".

### What to do

1. `$` means only new entries (not historical)
2. Commonly used with BLOCK

### Expected outcome

```bash
$ redis-cli XREAD BLOCK 0 STREAMS mystream $
# Only returns entries added after this command
```

---

## Transactions Section

## Stage 32: The INCR Command (1/3)

**Difficulty: Easy**

### Objective

Implement INCR to increment a number.

### What to do

1. Increment the integer value of a key by 1
2. Create key with value 0 if it doesn't exist
3. Return the new value

### Expected outcome

```bash
$ redis-cli INCR counter
(integer) 1
$ redis-cli INCR counter
(integer) 2
```

---

## Stage 33: The INCR Command (2/3)

**Difficulty: Easy**

### Objective

Handle non-integer values in INCR.

### What to do

1. Return error if value is not an integer
2. Error message: "ERR value is not an integer or out of range"

### Expected outcome

```bash
$ redis-cli SET mykey "hello"
OK
$ redis-cli INCR mykey
(error) ERR value is not an integer or out of range
```

---

## Stage 34: The INCR Command (3/3)

**Difficulty: Easy**

### Objective

Handle integer overflow in INCR.

### What to do

1. Check for overflow beyond 64-bit signed integer
2. Return error if overflow would occur

---

## Stage 35: The MULTI Command

**Difficulty: Easy**

### Objective

Implement MULTI to start a transaction.

### What to do

1. MULTI begins a transaction
2. Enter a mode where commands are queued
3. Return `+OK\r\n`

### Expected outcome

```bash
$ redis-cli MULTI
OK
```

---

## Stage 36: The EXEC Command

**Difficulty: Easy**

### Objective

Implement EXEC to execute queued commands.

### What to do

1. Execute all queued commands atomically
2. Return array of results
3. Exit transaction mode

### Expected outcome

```bash
$ redis-cli MULTI
OK
$ redis-cli SET key value
QUEUED
$ redis-cli EXEC
1) OK
```

---

## Stage 37: Empty Transaction

**Difficulty: Hard**

### Objective

Handle EXEC with no queued commands.

### What to do

1. Return empty array
2. Exit transaction mode

### Expected outcome

```bash
$ redis-cli MULTI
OK
$ redis-cli EXEC
(empty array)
```

---

## Stage 38: Queueing Commands

**Difficulty: Medium**

### Objective

Queue multiple commands during transaction.

### What to do

1. Store commands without executing them
2. Return "QUEUED" for each command
3. Maintain order

### Expected outcome

```bash
$ redis-cli MULTI
OK
$ redis-cli SET key1 value1
QUEUED
$ redis-cli GET key1
QUEUED
$ redis-cli INCR counter
QUEUED
```

---

## Stage 39: Executing a Transaction

**Difficulty: Hard**

### Objective

Execute all queued commands atomically.

### What to do

1. Execute commands in order
2. Return all results as an array
3. Ensure atomicity (no interleaving with other clients)

### Expected outcome

```bash
$ redis-cli EXEC
1) OK
2) "value1"
3) (integer) 1
```

---

## Stage 40: The DISCARD Command

**Difficulty: Easy**

### Objective

Implement DISCARD to cancel a transaction.

### What to do

1. Clear queued commands
2. Exit transaction mode
3. Return `+OK\r\n`

### Expected outcome

```bash
$ redis-cli MULTI
OK
$ redis-cli SET key value
QUEUED
$ redis-cli DISCARD
OK
```

---

## Stage 41: Failures Within Transactions

**Difficulty: Medium**

### Objective

Handle command errors during EXEC.

### What to do

1. Continue executing even if a command fails
2. Return error for failed command
3. Execute remaining commands

### Expected outcome

```bash
$ redis-cli EXEC
1) OK
2) (error) ERR ...
3) OK
```

---

## Stage 42: Multiple Transactions

**Difficulty: Medium**

### Objective

Support multiple sequential transactions.

### What to do

1. Each MULTI starts a fresh transaction
2. Clear state after EXEC/DISCARD
3. Support back-to-back transactions

---

## Replication Section

## Stage 43: Configure Listening Port

**Difficulty: Easy**

### Objective

Add command-line argument for port configuration.

### What to do

1. Support `--port <number>` argument
2. Default to 6379 if not specified
3. Bind to the specified port

### Expected outcome

```bash
$ ./redis-server --port 6380
# Server listens on port 6380
```

---

## Stage 44: The INFO Command

**Difficulty: Easy**

### Objective

Implement INFO replication command.

### What to do

1. Return replication information
2. Show role (master/slave)
3. Format: bulk string with key:value pairs

### Expected outcome

```bash
$ redis-cli INFO replication
role:master
```

---

## Stage 45: The INFO Command on a Replica

**Difficulty: Medium**

### Objective

Configure server as replica with --replicaof.

### What to do

1. Support `--replicaof <host> <port>` argument
2. INFO should return role:slave
3. Don't connect to master yet

### Expected outcome

```bash
$ ./redis-server --replicaof localhost 6379
$ redis-cli INFO replication
role:slave
```

---

## Stage 46: Initial Replication ID and Offset

**Difficulty: Easy**

### Objective

Add replication ID and offset to INFO.

### What to do

1. Generate 40-character random replication ID
2. Initialize offset to 0
3. Include in INFO output

### Expected outcome

```bash
$ redis-cli INFO replication
role:master
master_replid:8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb
master_repl_offset:0
```

---

## Stage 47-49: Send Handshake (1/3, 2/3, 3/3)

**Difficulty: Easy to Medium**

### Objective

Implement the replication handshake from replica to master.

### What to do

1. **Part 1**: Send PING to master
2. **Part 2**: Send REPLCONF listening-port
3. **Part 3**: Send REPLCONF capa psync2

### Expected outcome

- Replica connects to master
- Sends three commands in sequence
- Receives acknowledgments

### Implementation hints

```python
# Replica sends:
# 1. PING
# 2. REPLCONF listening-port <PORT>
# 3. REPLCONF capa psync2
```

---

## Stage 50-51: Receive Handshake (1/2, 2/2)

**Difficulty: Easy**

### Objective

Master responds to replica handshake.

### What to do

1. **Part 1**: Respond to PING with +PONG
2. **Part 2**: Respond to REPLCONF with +OK

### Expected outcome

- Master accepts handshake commands
- Sends proper responses

---

## Stage 52: Empty RDB Transfer

**Difficulty: Easy**

### Objective

Implement PSYNC and send empty RDB file.

### What to do

1. Respond to PSYNC with +FULLRESYNC
2. Send an empty RDB file
3. RDB file format: specific binary format

### Expected outcome

```bash
# Master sends:
+FULLRESYNC <replid> 0\r\n
$<length>\r\n<RDB bytes>
```

### Implementation hints

- Empty RDB in hex: `524544495330303131fa0972656469732d76657205372e322e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2`

---

## Stage 53: Single-Replica Propagation

**Difficulty: Medium**

### Objective

Propagate write commands to connected replicas.

### What to do

1. After PSYNC, send all write commands to replicas
2. Track which commands to propagate (SET, DEL, etc.)
3. Use RESP format

### Expected outcome

- Replica receives and executes write commands
- Data stays in sync with master

---

## Stage 54: Multi-Replica Propagation

**Difficulty: Hard**

### Objective

Handle multiple replicas simultaneously.

### What to do

1. Track all connected replicas
2. Send commands to all replicas
3. Handle replica disconnections gracefully

---

## Stage 55: Command Processing

**Difficulty: Hard**

### Objective

Track replication offset correctly.

### What to do

1. Increment offset for each byte sent
2. Track offset per replica
3. Update master offset

### Implementation hints

- Offset = total bytes of commands sent

---

## Stage 56: ACKs with No Commands

**Difficulty: Easy**

### Objective

Implement REPLCONF GETACK.

### What to do

1. Master sends REPLCONF GETACK \*
2. Replica responds with REPLCONF ACK <offset>
3. Use for checking replica status

### Expected outcome

```bash
# Master sends:
*3\r\n$8\r\nREPLCONF\r\n$6\r\nGETACK\r\n$1\r\n*\r\n
# Replica responds:
*3\r\n$8\r\nREPLCONF\r\n$3\r\nACK\r\n$1\r\n0\r\n
```

---

## Stage 57: ACKs with Commands

**Difficulty: Medium**

### Objective

Replica tracks its replication offset.

### What to do

1. Replica increments offset for commands received
2. Returns correct offset in ACK
3. Doesn't count REPLCONF GETACK itself

---

## Stage 58: WAIT with No Replicas

**Difficulty: Medium**

### Objective

Implement WAIT command for replication acknowledgment.

### What to do

1. WAIT numreplicas timeout
2. Return immediately if no replicas
3. Return 0

### Expected outcome

```bash
$ redis-cli WAIT 1 1000
(integer) 0
```

---

## Stage 59: WAIT with No Commands

**Difficulty: Medium**

### Objective

Handle WAIT when no commands need acknowledgment.

### What to do

1. Return immediately if replica offset is current
2. Don't need to wait for ACK

---

## Stage 60: WAIT with Multiple Commands

**Difficulty: Hard**

### Objective

Wait for replicas to acknowledge recent writes.

### What to do

1. Send GETACK to all replicas
2. Count how many replicas catch up within timeout
3. Return the count

### Expected outcome

```bash
$ redis-cli SET key value
OK
$ redis-cli WAIT 1 1000
(integer) 1  # One replica acknowledged
```

---

## RDB Persistence Section

## Stage 61: RDB File Config

**Difficulty: Easy**

### Objective

Support --dir and --dbfilename configuration.

### What to do

1. Accept `--dir <directory>` for RDB location
2. Accept `--dbfilename <filename>` for RDB filename
3. Implement CONFIG GET for these parameters

### Expected outcome

```bash
$ redis-cli CONFIG GET dir
1) "dir"
2) "/tmp/redis-files"
```

---

## Stage 62: Read a Key

**Difficulty: Medium**

### Objective

Parse and load RDB file on startup.

### What to do

1. Read RDB file if it exists
2. Parse the binary format
3. Load key-value pairs into memory

### Implementation hints

- RDB format is binary
- Contains magic string "REDIS"
- Has sections for metadata and data

---

## Stage 63: Read a String Value

**Difficulty: Medium**

### Objective

Parse string values from RDB.

### What to do

1. Understand length encoding in RDB
2. Read string data
3. Store in memory

---

## Stage 64: Read Multiple Keys

**Difficulty: Medium**

### Objective

Load all keys from RDB file.

### What to do

1. Iterate through all database sections
2. Load all key-value pairs
3. Handle different value types

---

## Stage 65: Read Multiple String Values

**Difficulty: Medium**

### Objective

Support multiple databases in RDB.

### What to do

1. Parse database selector opcodes
2. Load keys into appropriate database
3. Support database 0 and beyond

---

## Stage 66: Read Value with Expiry

**Difficulty: Medium**

### Objective

Load keys with TTL from RDB.

### What to do

1. Parse expiry timestamps (seconds or milliseconds)
2. Set expiration times
3. Delete already-expired keys

### Implementation hints

- Opcode 0xFD: expiry in seconds
- Opcode 0xFC: expiry in milliseconds

---

## Pub/Sub Section

## Stage 67: Subscribe to a Channel

**Difficulty: Easy**

### Objective

Implement SUBSCRIBE command.

### What to do

1. Subscribe client to a channel
2. Track subscriptions per client
3. Return subscription confirmation

### Expected outcome

```bash
$ redis-cli SUBSCRIBE mychannel
1) "subscribe"
2) "mychannel"
3) (integer) 1
```

---

## Stage 68: Subscribe to Multiple Channels

**Difficulty: Easy**

### Objective

Support subscribing to multiple channels.

### What to do

1. Accept multiple channel names
2. Send confirmation for each
3. Track all subscriptions

### Expected outcome

```bash
$ redis-cli SUBSCRIBE ch1 ch2 ch3
# Returns 3 subscription confirmations
```

---

## Stage 69: Enter Subscribed Mode

**Difficulty: Medium**

### Objective

Put client in pub/sub mode.

### What to do

1. Track client mode (normal vs subscribed)
2. Reject regular commands in subscribed mode
3. Only allow pub/sub commands

### Implementation hints

- Only SUBSCRIBE, UNSUBSCRIBE, PSUBSCRIBE, PUNSUBSCRIBE, PING, QUIT allowed

---

## Stage 70: PING in Subscribed Mode

**Difficulty: Easy**

### Objective

Allow PING in subscribed mode.

### What to do

1. Respond to PING while subscribed
2. Format response for pub/sub mode

### Expected outcome

```bash
$ redis-cli PING
1) "pong"
2) ""
```

---

## Stage 71: Publish a Message

**Difficulty: Easy**

### Objective

Implement PUBLISH command.

### What to do

1. PUBLISH sends message to a channel
2. Return number of subscribers who received it
3. Don't deliver yet (next stage)

### Expected outcome

```bash
$ redis-cli PUBLISH mychannel "Hello"
(integer) 0  # No subscribers yet
```

---

## Stage 72: Deliver Messages

**Difficulty: Hard**

### Objective

Deliver published messages to subscribers.

### What to do

1. Find all clients subscribed to channel
2. Send message to each subscriber
3. Format as message array

### Expected outcome

```bash
# Subscriber receives:
1) "message"
2) "mychannel"
3) "Hello"
```

### Implementation hints

- Need to track channel -> subscribers mapping
- Send to all matching subscribers

---

## Stage 73: Unsubscribe

**Difficulty: Medium**

### Objective

Implement UNSUBSCRIBE command.

### What to do

1. Remove channel subscriptions
2. Send confirmation for each
3. Exit subscribed mode if no subscriptions remain

### Expected outcome

```bash
$ redis-cli UNSUBSCRIBE mychannel
1) "unsubscribe"
2) "mychannel"
3) (integer) 0
```

---

## Sorted Sets Section

## Stage 74: Create a Sorted Set

**Difficulty: Easy**

### Objective

Implement ZADD command.

### What to do

1. Create sorted set data structure
2. Store members with scores
3. Maintain sorted order

### Expected outcome

```bash
$ redis-cli ZADD myzset 1 "one"
(integer) 1
```

### Implementation hints

- Use sorted data structure (e.g., skip list or tree)
- Store: {member: score}
- Sort by score, then lexicographically

---

## Stage 75: Add Members

**Difficulty: Medium**

### Objective

Add multiple members to sorted set.

### What to do

1. Support multiple score-member pairs
2. Update scores if member exists
3. Return count of new members added

### Expected outcome

```bash
$ redis-cli ZADD myzset 1 "one" 2 "two" 3 "three"
(integer) 3
```

---

## Stage 76: Retrieve Member Rank

**Difficulty: Medium**

### Objective

Implement ZRANK command.

### What to do

1. Return the rank (position) of a member
2. Ranks are 0-indexed
3. Return nil for non-existent members

### Expected outcome

```bash
$ redis-cli ZRANK myzset "two"
(integer) 1
```

---

## Stage 77: List Sorted Set Members

**Difficulty: Easy**

### Objective

Implement ZRANGE command.

### What to do

1. Return members in score order
2. Support start and stop indexes
3. Optionally include scores with WITHSCORES

### Expected outcome

```bash
$ redis-cli ZRANGE myzset 0 -1
1) "one"
2) "two"
3) "three"
```

---

## Stage 78: ZRANGE with Negative Indexes

**Difficulty: Easy**

### Objective

Support negative indexes in ZRANGE.

### What to do

1. -1 is last element, -2 is second-to-last, etc.
2. Convert to positive indexes

---

## Stage 79: Count Sorted Set Members

**Difficulty: Easy**

### Objective

Implement ZCARD command.

### What to do

1. Return the number of members
2. Return 0 for non-existent keys

### Expected outcome

```bash
$ redis-cli ZCARD myzset
(integer) 3
```

---

## Stage 80: Retrieve Member Score

**Difficulty: Medium**

### Objective

Implement ZSCORE command.

### What to do

1. Return the score of a member
2. Return nil for non-existent members

### Expected outcome

```bash
$ redis-cli ZSCORE myzset "two"
"2"
```

---

## Stage 81: Remove a Member

**Difficulty: Easy**

### Objective

Implement ZREM command.

### What to do

1. Remove specified members
2. Return count of removed members

### Expected outcome

```bash
$ redis-cli ZREM myzset "two"
(integer) 1
```

---

## Geospatial Commands Section

## Stage 82: Respond to GEOADD

**Difficulty: Easy**

### Objective

Implement GEOADD command structure.

### What to do

1. Accept GEOADD syntax
2. Parse longitude, latitude, member
3. Don't validate or store yet

### Expected outcome

```bash
$ redis-cli GEOADD locations 13.361389 38.115556 "Palermo"
(integer) 1
```

---

## Stage 83: Validate Coordinates

**Difficulty: Easy**

### Objective

Validate longitude and latitude ranges.

### What to do

1. Longitude: -180 to 180
2. Latitude: -85.05112878 to 85.05112878
3. Return error for invalid coordinates

---

## Stage 84: Store a Location

**Difficulty: Medium**

### Objective

Store geospatial data (internally as sorted set).

### What to do

1. Convert coordinates to geohash
2. Store as sorted set with geohash as score
3. Use Geohash algorithm

### Implementation hints

- Redis uses sorted sets internally for geo commands
- Score is the 52-bit geohash

---

## Stage 85: Calculate Location Score

**Difficulty: Hard**

### Objective

Implement geohash calculation.

### What to do

1. Convert lat/lon to geohash
2. Use interleaved bits
3. Encode as sorted set score

### Implementation hints

- This is complex math
- Research geohash algorithm
- Use existing libraries if needed

---

## Stage 86: Respond to GEOPOS

**Difficulty: Easy**

### Objective

Implement GEOPOS command.

### What to do

1. Return coordinates for given members
2. Decode from stored geohash
3. Return nil for non-existent members

### Expected outcome

```bash
$ redis-cli GEOPOS locations "Palermo"
1) 1) "13.36138933897018433"
   2) "38.11555639549629859"
```

---

## Stage 87: Decode Coordinates

**Difficulty: Hard**

### Objective

Decode geohash back to coordinates.

### What to do

1. Reverse the geohash algorithm
2. Convert score back to lat/lon
3. Handle precision/rounding

---

## Stage 88: Calculate Distance

**Difficulty: Medium**

### Objective

Implement GEODIST command.

### What to do

1. Calculate distance between two members
2. Use Haversine formula
3. Support units: m, km, mi, ft

### Expected outcome

```bash
$ redis-cli GEODIST locations "Palermo" "Catania" km
"166.2742"
```

### Implementation hints

- Haversine formula for spherical distance
- Earth radius ≈ 6371 km

---

## Stage 89: Search Within Radius

**Difficulty: Easy**

### Objective

Implement GEORADIUS command.

### What to do

1. Find members within radius of coordinates
2. Return matching members
3. Support unit parameter

### Expected outcome

```bash
$ redis-cli GEORADIUS locations 15 37 200 km
1) "Palermo"
2) "Catania"
```

---

## Authentication Section

## Stage 90: Respond to ACL WHOAMI

**Difficulty: Easy**

### Objective

Implement ACL WHOAMI command.

### What to do

1. Return current username
2. Default user is "default"

### Expected outcome

```bash
$ redis-cli ACL WHOAMI
"default"
```

---

## Stage 91: Respond to ACL GETUSER

**Difficulty: Easy**

### Objective

Implement ACL GETUSER command.

### What to do

1. Return user information
2. Show flags and permissions
3. Return nil for non-existent users

### Expected outcome

```bash
$ redis-cli ACL GETUSER default
1) "flags"
2) 1) "on"
   2) "nopass"
```

---

## Stage 92: The nopass Flag

**Difficulty: Easy**

### Objective

Show nopass flag for users without passwords.

### What to do

1. Track whether user has password
2. Include "nopass" in flags if no password set

---

## Stage 93: The passwords Property

**Difficulty: Easy**

### Objective

Add passwords property to ACL GETUSER.

### What to do

1. Show hashed passwords
2. Return empty array if nopass

### Expected outcome

```bash
$ redis-cli ACL GETUSER default
...
3) "passwords"
4) (empty array)
```

---

## Stage 94: Setting Default User Password

**Difficulty: Medium**

### Objective

Implement ACL SETUSER to set passwords.

### What to do

1. Parse ACL SETUSER command
2. Support >password syntax to add password
3. Hash password (SHA256)
4. Remove nopass flag

### Expected outcome

```bash
$ redis-cli ACL SETUSER default >mypassword
OK
```

---

## Stage 95: The AUTH Command

**Difficulty: Medium**

### Objective

Implement AUTH command.

### What to do

1. Accept username and password
2. Verify against stored hash
3. Return OK or error

### Expected outcome

```bash
$ redis-cli AUTH default mypassword
OK
```

---

## Stage 96: Enforce Authentication

**Difficulty: Medium**

### Objective

Require authentication for protected commands.

### What to do

1. Track client authentication state
2. Reject commands if not authenticated
3. Allow AUTH, HELLO, QUIT without auth

### Expected outcome

```bash
$ redis-cli GET key
(error) NOAUTH Authentication required
```

---

## Stage 97: Authenticate Using AUTH

**Difficulty: Medium**

### Objective

Complete authentication flow.

### What to do

1. Client authenticates with AUTH
2. Client can now execute commands
3. Track per-connection auth state

### Expected outcome

```bash
$ redis-cli AUTH default mypassword
OK
$ redis-cli GET key
"value"
```

---

## Implementation Roadmap

### Phase 1: Core Server (Stages 1-7)

- TCP server basics
- Basic commands: PING, ECHO, SET, GET
- Expiration

### Phase 2: Data Structures (Stages 8-18)

- Lists with blocking operations

### Phase 3: Advanced Data (Stages 19-31)

- Streams with complex querying

### Phase 4: Transactions (Stages 32-42)

- MULTI/EXEC/DISCARD
- Atomic operations

### Phase 5: Replication (Stages 43-60)

- Master-replica setup
- Command propagation
- Acknowledgments

### Phase 6: Persistence (Stages 61-66)

- RDB file format
- Loading and saving

### Phase 7: Pub/Sub (Stages 67-73)

- Message broadcasting

### Phase 8: Advanced Structures (Stages 74-81)

- Sorted sets

### Phase 9: Geospatial (Stages 82-89)

- Location-based commands

### Phase 10: Security (Stages 90-97)

- ACL and authentication

---

## Testing Your Implementation

For each stage, test using `redis-cli` or write automated tests:

```bash
# Example test script
redis-cli PING
redis-cli SET mykey "Hello"
redis-cli GET mykey
redis-cli SET session:123 "data" PX 1000
sleep 1
redis-cli GET session:123  # Should return nil
```

---

## Resources

1. **Redis Protocol Specification**: https://redis.io/docs/reference/protocol-spec/
2. **RESP Protocol**: Learn the Redis Serialization Protocol format
3. **RDB Format**: Study the binary format for persistence
4. **Geohash Algorithm**: For geospatial commands
5. **Redis Commands Documentation**: https://redis.io/commands/

---

## Tips for Success

1. **Start simple**: Get each stage working before moving to the next
2. **Test thoroughly**: Use redis-cli to verify behavior
3. **Read the protocol**: Understanding RESP is crucial
4. **Handle edge cases**: Empty lists, expired keys, invalid input
5. **Use existing Redis**: Run official Redis to compare behavior
6. **Debug incrementally**: Print protocol messages to understand flow
7. **Concurrency matters**: Use locks/channels appropriately
8. **Binary data**: Be careful with RDB file parsing (use bytes, not strings)

---

## Conclusion

Building Redis from scratch teaches you:

- Network programming and protocols
- In-memory data structures
- Concurrent programming
- Distributed systems (replication)
- Binary file formats (RDB)
- Authentication and security

Take your time with each stage, understand the concepts, and have fun building one of the most popular databases from the ground up!

Good luck! 🚀
