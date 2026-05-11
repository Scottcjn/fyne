// Package async provides unbounded channel and queue structures that are
// designed for caching an unlimited number of a concrete type. For better
// performance, a given type should be less than or equal to 16 bytes.
//
// The difference between an unbounded channel and a queue is that unbounded
// channels can utilize select and channel semantics, whereas queues cannot.
// A user of this package should balance this tradeoff. For instance, an unbounded
// channel can provide zero waiting cost when trying to receive an object
// when the receiving select statement has a default case, while a queue can
// only receive the object after some amount of time. Depending on the
// number of queue item producers, the receiving time may increase accordingly.
//
// Delicate dance: One must be aware that an unbounded channel may lead to
// OOM when the consuming speed of the buffer is consistently lower than the
// producing speed. However, such a channel may be useful for event
// delivery if the consumer of the channel consumes the incoming events
// forever, such as event processing.
package async
