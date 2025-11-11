# Casino Transaction Management System: Message Queue

We’ll use [RabbitMQ](https://www.rabbitmq.com/) as our primary message bus system.

Every transaction is pushed to the queue against the user’s ID.

Topic structure: `users.<user_id>.transactions`

Topic message/body structure:
```json
{
	"user_id": 777,  // User ID
	"type": "bet",   // Enum: `bet`, `win`
	"amount": 77788  // Fixed point amoun in cents: $ 777.88 is `77788`
}
```

Example of producers/exchange/consumers communication:
```mermaid
flowchart LR
	P((P))
	X{{X}}
	Q1[[Q₁]]
	Q2[[Q₂]]
	C1((C₁))
	C2((C₂))

	P --> X
	X -- users.#42;.transactions --> Q1
	X -- users.666.transactions --> Q2
	X -- users.777.transactions --> Q2
	Q1 --> C1
	Q2 --> C2

	class P mermaid-producer
	class X mermaid-exchange
	class Q1 mermaid-queue
	class Q2 mermaid-queue
	class C1 mermaid-consumer
	class C2 mermaid-consumer
```

Here:
* consumer C₁ consumes all transactions of all users;
* consumer C₂ consumes transactions of users #666 and #777.
