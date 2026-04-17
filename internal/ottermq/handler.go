package ottermq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type Handler struct {
	c *Client
}

func NewHandler(c *Client) *Handler {
	return &Handler{c: c}
}

func (h *Handler) Register(s *server.MCPServer) {
	// Overview & health
	s.AddTool(mcp.NewTool("get_overview",
		mcp.WithDescription("Get broker overview: version, connections, channels, queues, messages, message rates"),
	), h.getOverview)

	s.AddTool(mcp.NewTool("check_health",
		mcp.WithDescription("Check broker health status"),
	), h.checkHealth)

	// Queues
	s.AddTool(mcp.NewTool("list_queues",
		mcp.WithDescription("List all queues across all vhosts"),
	), h.listQueues)

	s.AddTool(mcp.NewTool("get_queue",
		mcp.WithDescription("Get details of a specific queue"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name (use '/' for the default vhost)")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Queue name")),
	), h.getQueue)

	s.AddTool(mcp.NewTool("create_queue",
		mcp.WithDescription("Declare a queue"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Queue name")),
		mcp.WithBoolean("durable", mcp.Description("Survive broker restarts (default: true)")),
		mcp.WithBoolean("auto_delete", mcp.Description("Delete when last consumer unsubscribes (default: false)")),
	), h.createQueue)

	s.AddTool(mcp.NewTool("delete_queue",
		mcp.WithDescription("Delete a queue"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Queue name")),
		mcp.WithBoolean("if_unused", mcp.Description("Only delete if no consumers")),
		mcp.WithBoolean("if_empty", mcp.Description("Only delete if no messages")),
	), h.deleteQueue)

	s.AddTool(mcp.NewTool("purge_queue",
		mcp.WithDescription("Remove all messages from a queue"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Queue name")),
	), h.purgeQueue)

	s.AddTool(mcp.NewTool("get_messages",
		mcp.WithDescription("Peek at messages in a queue (non-destructive by default)"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Queue name")),
		mcp.WithNumber("count", mcp.Description("Max number of messages to return (default: 10)")),
		mcp.WithBoolean("ack_mode", mcp.Description("Ack and remove messages (default: false — requeue)")),
	), h.getMessages)

	// Exchanges
	s.AddTool(mcp.NewTool("list_exchanges",
		mcp.WithDescription("List all exchanges across all vhosts"),
	), h.listExchanges)

	s.AddTool(mcp.NewTool("get_exchange",
		mcp.WithDescription("Get details of a specific exchange"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("exchange", mcp.Description("Exchange name (empty string for AMQP default)")),
	), h.getExchange)

	s.AddTool(mcp.NewTool("create_exchange",
		mcp.WithDescription("Declare an exchange"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("exchange", mcp.Required(), mcp.Description("Exchange name")),
		mcp.WithString("type", mcp.Required(), mcp.Description("Exchange type: direct, fanout, topic, headers")),
		mcp.WithBoolean("durable", mcp.Description("Survive broker restarts (default: true)")),
		mcp.WithBoolean("auto_delete", mcp.Description("Delete when last binding is removed (default: false)")),
	), h.createExchange)

	s.AddTool(mcp.NewTool("delete_exchange",
		mcp.WithDescription("Delete an exchange"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("exchange", mcp.Required(), mcp.Description("Exchange name")),
	), h.deleteExchange)

	s.AddTool(mcp.NewTool("publish_message",
		mcp.WithDescription("Publish a message to an exchange"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("exchange", mcp.Description("Exchange name (empty for AMQP default)")),
		mcp.WithString("routing_key", mcp.Required(), mcp.Description("Routing key")),
		mcp.WithString("body", mcp.Required(), mcp.Description("Message body")),
		mcp.WithString("content_type", mcp.Description("Content type (default: text/plain)")),
	), h.publishMessage)

	// Bindings
	s.AddTool(mcp.NewTool("list_bindings",
		mcp.WithDescription("List bindings, optionally filtered by vhost"),
		mcp.WithString("vhost", mcp.Description("Virtual host name (omit for all vhosts)")),
	), h.listBindings)

	s.AddTool(mcp.NewTool("create_binding",
		mcp.WithDescription("Create a binding between an exchange and a queue"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("exchange", mcp.Required(), mcp.Description("Source exchange name")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Destination queue name")),
		mcp.WithString("routing_key", mcp.Description("Routing key (default: queue name)")),
	), h.createBinding)

	s.AddTool(mcp.NewTool("delete_binding",
		mcp.WithDescription("Remove a binding between an exchange and a queue"),
		mcp.WithString("vhost", mcp.Required(), mcp.Description("Virtual host name")),
		mcp.WithString("exchange", mcp.Required(), mcp.Description("Source exchange name")),
		mcp.WithString("queue", mcp.Required(), mcp.Description("Destination queue name")),
		mcp.WithString("routing_key", mcp.Description("Routing key")),
	), h.deleteBinding)

	// Connections
	s.AddTool(mcp.NewTool("list_connections",
		mcp.WithDescription("List all active connections"),
	), h.listConnections)

	s.AddTool(mcp.NewTool("close_connection",
		mcp.WithDescription("Force-close a connection"),
		mcp.WithString("name", mcp.Required(), mcp.Description("Connection name")),
		mcp.WithString("reason", mcp.Description("Reason for closing (default: 'Closed by management')")),
	), h.closeConnection)

	// Consumers
	s.AddTool(mcp.NewTool("list_consumers",
		mcp.WithDescription("List all consumers, optionally scoped by vhost and queue"),
		mcp.WithString("vhost", mcp.Description("Virtual host name")),
		mcp.WithString("queue", mcp.Description("Queue name")),
	), h.listConsumers)

	// VHosts
	s.AddTool(mcp.NewTool("list_vhosts",
		mcp.WithDescription("List all virtual hosts"),
	), h.listVHosts)

	s.AddTool(mcp.NewTool("create_vhost",
		mcp.WithDescription("Create a virtual host"),
		mcp.WithString("name", mcp.Required(), mcp.Description("Virtual host name")),
	), h.createVHost)

	s.AddTool(mcp.NewTool("delete_vhost",
		mcp.WithDescription("Delete a virtual host and all its resources"),
		mcp.WithString("name", mcp.Required(), mcp.Description("Virtual host name")),
	), h.deleteVHost)

	// Users
	s.AddTool(mcp.NewTool("list_users",
		mcp.WithDescription("List all users"),
	), h.listUsers)

	s.AddTool(mcp.NewTool("create_user",
		mcp.WithDescription("Create a new user"),
		mcp.WithString("username", mcp.Required(), mcp.Description("Username")),
		mcp.WithString("password", mcp.Required(), mcp.Description("Password")),
	), h.createUser)

	s.AddTool(mcp.NewTool("delete_user",
		mcp.WithDescription("Delete a user"),
		mcp.WithString("username", mcp.Required(), mcp.Description("Username")),
	), h.deleteUser)
}

// helpers

func jsonText(v json.RawMessage) *mcp.CallToolResult {
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, v, "", "  "); err != nil {
		return mcp.NewToolResultText(string(v))
	}
	return mcp.NewToolResultText(pretty.String())
}

func ok(msg string) *mcp.CallToolResult {
	return mcp.NewToolResultText(msg)
}

func apiErr(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(err.Error())
}

// Overview & health handlers

func (h *Handler) getOverview(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/overview")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) checkHealth(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/health/checks/alarms")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

// Queue handlers

func (h *Handler) listQueues(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/queues")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) getQueue(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	raw, apiError := h.c.get(ctx, "/queues/"+pathEscape(vhost)+"/"+pathEscape(queue))
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) createQueue(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	durable := req.GetBool("durable", true)
	autoDelete := req.GetBool("auto_delete", false)

	body := map[string]any{"durable": durable, "auto_delete": autoDelete}
	raw, apiError := h.c.post(ctx, "/queues/"+pathEscape(vhost)+"/"+pathEscape(queue), body)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) deleteQueue(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	path := "/queues/" + pathEscape(vhost) + "/" + pathEscape(queue)
	params := []string{}
	if req.GetBool("if_unused", false) {
		params = append(params, "ifUnused=true")
	}
	if req.GetBool("if_empty", false) {
		params = append(params, "ifEmpty=true")
	}
	if len(params) > 0 {
		path += "?" + joinParams(params)
	}
	if apiError := h.c.delete(ctx, path); apiError != nil {
		return apiErr(apiError), nil
	}
	return ok(fmt.Sprintf("Queue %q deleted", queue)), nil
}

func (h *Handler) purgeQueue(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	if apiError := h.c.delete(ctx, "/queues/"+pathEscape(vhost)+"/"+pathEscape(queue)+"/content"); apiError != nil {
		return apiErr(apiError), nil
	}
	return ok(fmt.Sprintf("Queue %q purged", queue)), nil
}

func (h *Handler) getMessages(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	count := req.GetInt("count", 10)
	ackMode := req.GetBool("ack_mode", false)
	ackStr := "ack_requeue_true"
	if ackMode {
		ackStr = "ack_requeue_false"
	}
	body := map[string]any{"message_count": count, "ackmode": ackStr, "encoding": "auto"}
	raw, apiError := h.c.post(ctx, "/queues/"+pathEscape(vhost)+"/"+pathEscape(queue)+"/get", body)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

// Exchange handlers

func (h *Handler) listExchanges(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/exchanges")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) getExchange(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	exchange := req.GetString("exchange", "")
	raw, apiError := h.c.get(ctx, "/exchanges/"+pathEscape(vhost)+"/"+exchangeSegment(exchange))
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) createExchange(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	exchange, err := req.RequireString("exchange")
	if err != nil {
		return apiErr(err), nil
	}
	exchType, err := req.RequireString("type")
	if err != nil {
		return apiErr(err), nil
	}
	body := map[string]any{
		"type":        exchType,
		"durable":     req.GetBool("durable", true),
		"auto_delete": req.GetBool("auto_delete", false),
	}
	raw, apiError := h.c.post(ctx, "/exchanges/"+pathEscape(vhost)+"/"+exchangeSegment(exchange), body)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) deleteExchange(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	exchange, err := req.RequireString("exchange")
	if err != nil {
		return apiErr(err), nil
	}
	if apiError := h.c.delete(ctx, "/exchanges/"+pathEscape(vhost)+"/"+exchangeSegment(exchange)); apiError != nil {
		return apiErr(apiError), nil
	}
	return ok(fmt.Sprintf("Exchange %q deleted", exchange)), nil
}

func (h *Handler) publishMessage(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	exchange := req.GetString("exchange", "")
	routingKey, err := req.RequireString("routing_key")
	if err != nil {
		return apiErr(err), nil
	}
	body, err := req.RequireString("body")
	if err != nil {
		return apiErr(err), nil
	}
	contentType := req.GetString("content_type", "text/plain")
	payload := map[string]any{
		"routing_key": routingKey,
		"payload":     body,
		"payload_encoding": "string",
		"properties": map[string]any{"content_type": contentType},
	}
	raw, apiError := h.c.post(ctx, "/exchanges/"+pathEscape(vhost)+"/"+exchangeSegment(exchange)+"/publish", payload)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

// Binding handlers

func (h *Handler) listBindings(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost := req.GetString("vhost", "")
	path := "/bindings"
	if vhost != "" {
		path = "/bindings/" + pathEscape(vhost)
	}
	raw, err := h.c.get(ctx, path)
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) createBinding(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	exchange, err := req.RequireString("exchange")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	routingKey := req.GetString("routing_key", queue)
	body := map[string]any{
		"vhost":       vhost,
		"source":      exchange,
		"destination": queue,
		"routing_key": routingKey,
	}
	raw, apiError := h.c.post(ctx, "/bindings", body)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) deleteBinding(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost, err := req.RequireString("vhost")
	if err != nil {
		return apiErr(err), nil
	}
	exchange, err := req.RequireString("exchange")
	if err != nil {
		return apiErr(err), nil
	}
	queue, err := req.RequireString("queue")
	if err != nil {
		return apiErr(err), nil
	}
	routingKey := req.GetString("routing_key", queue)
	body := map[string]any{
		"vhost":       vhost,
		"source":      exchange,
		"destination": queue,
		"routing_key": routingKey,
	}
	raw, apiError := h.c.post(ctx, "/bindings/delete", body)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

// Connection handlers

func (h *Handler) listConnections(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/connections")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) closeConnection(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return apiErr(err), nil
	}
	reason := req.GetString("reason", "Closed by management")
	path := "/connections/" + pathEscape(name) + "?reason=" + pathEscape(reason)
	if apiError := h.c.delete(ctx, path); apiError != nil {
		return apiErr(apiError), nil
	}
	return ok(fmt.Sprintf("Connection %q closed", name)), nil
}

// Consumer handlers

func (h *Handler) listConsumers(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vhost := req.GetString("vhost", "")
	queue := req.GetString("queue", "")
	path := "/consumers"
	if vhost != "" && queue != "" {
		path = "/consumers/" + pathEscape(vhost) + "/" + pathEscape(queue)
	} else if vhost != "" {
		path = "/consumers/" + pathEscape(vhost)
	}
	raw, err := h.c.get(ctx, path)
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

// VHost handlers

func (h *Handler) listVHosts(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/vhosts")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) createVHost(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return apiErr(err), nil
	}
	raw, apiError := h.c.post(ctx, "/vhosts/"+pathEscape(name), nil)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) deleteVHost(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return apiErr(err), nil
	}
	if apiError := h.c.delete(ctx, "/vhosts/"+pathEscape(name)); apiError != nil {
		return apiErr(apiError), nil
	}
	return ok(fmt.Sprintf("VHost %q deleted", name)), nil
}

// User handlers

func (h *Handler) listUsers(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	raw, err := h.c.get(ctx, "/users")
	if err != nil {
		return apiErr(err), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) createUser(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := req.RequireString("username")
	if err != nil {
		return apiErr(err), nil
	}
	password, err := req.RequireString("password")
	if err != nil {
		return apiErr(err), nil
	}
	body := map[string]any{"username": username, "password": password}
	raw, apiError := h.c.post(ctx, "/users", body)
	if apiError != nil {
		return apiErr(apiError), nil
	}
	return jsonText(raw), nil
}

func (h *Handler) deleteUser(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := req.RequireString("username")
	if err != nil {
		return apiErr(err), nil
	}
	if apiError := h.c.delete(ctx, "/users/"+pathEscape(username)); apiError != nil {
		return apiErr(apiError), nil
	}
	return ok(fmt.Sprintf("User %q deleted", username)), nil
}

// util

func joinParams(parts []string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += "&"
		}
		result += p
	}
	return result
}

