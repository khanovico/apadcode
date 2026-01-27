from typing import Any, Dict, Optional


class ExchangeConfig:
    def __init__(
        self,
        name: str,
        exchange_type: str = "direct",
        durable: bool = False,
        auto_delete: bool = False,
        internal: bool = False,
        arguments: Optional[Dict[str, Any]] = None,
    ):
        self.name = name
        self.exchange_type = exchange_type
        self.durable = durable
        self.auto_delete = auto_delete
        self.internal = internal
        self.arguments = arguments or {}


class QueueConfig:
    def __init__(
        self,
        name: str,
        durable: bool = False,
        auto_delete: bool = False,
        exclusive: bool = False,
        arguments: Optional[Dict[str, Any]] = None,
    ):
        self.name = name
        self.durable = durable
        self.auto_delete = auto_delete
        self.exclusive = exclusive
        self.arguments = arguments or {}


class BindingConfig:
    def __init__(
        self,
        queue_name: str,
        routing_key: str,
        exchange: str,
        arguments: Optional[Dict[str, Any]] = None,
    ):
        self.queue_name = queue_name
        self.routing_key = routing_key
        self.exchange = exchange
        self.arguments = arguments or {}

