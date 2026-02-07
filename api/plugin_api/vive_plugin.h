/* Copyright (c) ViveSound, LLC. */
/* All rights reserved. */

#ifndef VIVE_PLUGIN_H
#define VIVE_PLUGIN_H

/**
 * \file vive_plugin.h
 *
 * \brief Native plugin interface for the ViveSound engine.
 *
 * To write a native plugin, include this header and implement the four
 * exported functions declared below: \ref vive_plugin_new,
 * \ref vive_plugin_process_frame, \ref vive_plugin_process_message, and
 * \ref vive_plugin_delete. No linking against the engine is required.
 *
 * Inside these functions the plugin can also call back into the engine through
 * the callbacks provided by the \ref vive_context that is passed to the plugin
 * on creation.
 *
 * \section compatibility Compatibility
 *
 * The ABI defined by this header preserves backward compatibility:
 *
 * - The signatures of existing functions are never changed.
 * - The existing fields of existing structures are never changed.
 * - New fields may only be added to the end of existing structures.
 * - New functions the plugin may implement can be added, but will be
 *   optional.
 *
 * \section threads Threads and safety
 *
 * The engine serializes calls to \ref vive_plugin_new and never constructs
 * two plugin instances concurrently.
 *
 * Once an instance is created, all its methods (frame processing, message
 * handling, and deletion) are invoked on a single thread and are serialized.
 *
 * The engine never calls the same instance from two threads at once, but it
 * may run different plugins, or different instances of the same plugin,
 * concurrently on different threads.
 *
 * The plugin may call the engine callbacks from any thread. Some callbacks
 * return an error if called in the wrong context. For example,
 * \ref vive_context::negotiate_encoding must be called during creation, from
 * within \ref vive_plugin_new.
 *
 * \section rtsafety Real-time safety
 *
 * A native plugin is executed in the context of the operating system real-time
 * audio processing thread. It must run quickly, must not block, and must take
 * care to prevent priority inversion.
 *
 * In particular, frame processing (\ref vive_plugin_process_frame) and message
 * processing (\ref vive_plugin_process_message) must be fast and non-blocking.
 * Any blocking work must be offloaded to run outside these calls, with the
 * result applied on a later call.
 *
 * The engine callbacks, including \ref vive_context::send_message, are
 * non-blocking too.
 *
 * \section flow Lifecycle and call flow
 *
 * The engine creates a separate plugin instance for each effect that uses the
 * plugin. For each instance the engine drives the following flow:
 *
 * - The engine calls \ref vive_plugin_new to create the instance. During this
 *   call the plugin may call \ref vive_context::negotiate_encoding to agree on
 *   the audio encoding, \ref vive_context::get_encoding to read it, and
 *   \ref vive_context::get_custom_config to read the custom configuration the
 *   application supplied over RPC when configuring the effect. The plugin
 *   returns an opaque instance pointer.
 * - While the instance is alive, the engine calls
 *   \ref vive_plugin_process_frame to process audio frames and
 *   \ref vive_plugin_process_message to deliver out-of-band messages,
 *   serialized on a single thread.
 * - At any time the plugin may call \ref vive_context::send_message to send
 *   out-of-band messages back to the engine.
 * - The engine calls \ref vive_plugin_delete to destroy the instance. This is
 *   the last call; afterwards the instance pointer and its context must no
 *   longer be used.
 */

#include <stddef.h>

/**
 * \brief Marks a function as exported from the plugin shared library.
 *
 * Expands to the compiler-specific attribute that makes the symbol visible so
 * the engine can resolve it after loading the library.
 */
#if defined(_WIN32)
  #define VIVE_EXPORT __declspec(dllexport)
#elif defined(__GNUC__)
  #define VIVE_EXPORT __attribute__((visibility("default")))
#else
  #define VIVE_EXPORT
#endif

#ifdef __cplusplus
extern "C" {
#endif

/**
 * \brief Audio encoding.
 *
 * Defines the format in which audio samples are passed to or from the plugin.
 */
typedef struct vive_encoding
{
    /** Number of samples per channel per second, in hertz. */
    unsigned int sample_rate;

    /** Number of audio channels. */
    unsigned int channel_count;
} vive_encoding;

/**
 * \brief Batch of audio samples to be processed by the plugin.
 *
 * Samples are interleaved: the array holds \c n_samples_per_channel groups,
 * each with one sample per channel, so \c samples has \c n_samples_per_channel
 * times \c channel_count \c float values.
 *
 * The frame is owned by the engine. The plugin reads and updates it in place
 * and must not retain the pointer, which is valid only during the call.
 */
typedef struct vive_frame
{
    /** Interleaved audio samples, owned by the engine. */
    float* samples;

    /** Number of samples per channel in this frame. */
    unsigned int n_samples_per_channel;

    /** Number of audio channels in this frame. */
    unsigned int channel_count;
} vive_frame;

/**
 * \brief Type of a message payload.
 *
 * Defines how the out-of-band message passed to or from the plugin is encoded.
 */
typedef enum vive_message_type
{
    /** The message has zero length and carries no payload. */
    VIVE_MESSAGE_EMPTY = 0,

    /**
     * \brief The payload is a fully serialized \c google.protobuf.Any.
     *
     * The bytes are a complete \c google.protobuf.Any in protobuf binary wire
     * format, including both its type URL and its value, not just the inner
     * value. The \c Any wraps an arbitrary plugin-specific message: the type
     * URL identifies the message type and the value holds its serialized
     * bytes. The plugin and the application agree out of band on the inner
     * message types.
     */
    VIVE_MESSAGE_PROTOBUF = 1
} vive_message_type;

/**
 * \brief Out-of-band control message sent to or from the plugin.
 *
 * The pointer is valid only until control returns, so the callee must copy the
 * message to keep it: the plugin copies messages passed to it, and the engine
 * copies messages the plugin sends.
 */
typedef struct vive_message
{
    /** How the payload in \c bytes is encoded. */
    vive_message_type type;

    /** Pointer to the message payload, owned by the caller. */
    const void* bytes;

    /** Size of the payload in bytes. */
    size_t n_bytes;
} vive_message;

/**
 * \brief Handle used by the plugin to communicate with the engine.
 *
 * The engine creates a context for each plugin instance and passes it to
 * \ref vive_plugin_new. It holds the callbacks the plugin uses to call back
 * into the engine, and is deleted together with the instance.
 */
typedef struct vive_context vive_context;
typedef struct vive_context
{
    /**
     * \brief Returns the audio encoding the plugin should use.
     *
     * May be called at any time. After \ref negotiate_encoding runs during
     * creation, it returns the negotiated encoding.
     *
     * \param context The context of the calling plugin instance.
     * \return The current audio encoding.
     */
    vive_encoding (*get_encoding)(vive_context* context);

    /**
     * \brief Negotiates the audio encoding during plugin creation.
     *
     * Must be called from within \ref vive_plugin_new; calling it later returns
     * an error and leaves the encoding unchanged.
     *
     * The engine suggests an encoding, chosen to minimize sample conversions,
     * which is reported by \ref get_encoding. The plugin may request a
     * different encoding, and the engine then converts audio between the host
     * and plugin encodings.
     *
     * Each non-zero field in \c encoding overrides the corresponding value from
     * the engine's suggested encoding, while a zero field keeps it. For
     * example, setting only \c sample_rate requests that rate but keeps the
     * suggested \c channel_count. On return \c encoding is filled with the
     * resulting values. Requesting an unsupported encoding, such as an invalid
     * sample rate, makes instance creation fail.
     *
     * \param context The context of the calling plugin instance.
     * \param encoding In/out; the requested encoding, updated in place with
     *        the resulting values. Owned by the caller.
     */
    void (*negotiate_encoding)(vive_context* context, vive_encoding* encoding);

    /**
     * \brief Returns the custom configuration passed during plugin creation.
     *
     * The returned message points to memory owned by the engine that stays
     * valid for the lifetime of the context. It is \c VIVE_MESSAGE_EMPTY when
     * no custom configuration was provided, or \c VIVE_MESSAGE_PROTOBUF
     * otherwise.
     *
     * \param context The context of the calling plugin instance.
     * \return The custom configuration message.
     */
    vive_message (*get_custom_config)(vive_context* context);

    /**
     * \brief Sends an out-of-band message from the plugin to the engine.
     *
     * The engine delivers the message asynchronously to the RPC clients that
     * subscribed to messages from this plugin or this plugin instance. The
     * call is non-blocking and may be made from any thread. The engine copies
     * the message, so the plugin keeps ownership of \c message and its payload.
     *
     * \param message The message to send. Owned by the caller.
     * \param context The context of the calling plugin instance.
     */
    void (*send_message)(vive_context* context, vive_message* message);
} vive_context;

/**
 * \brief Opaque handle to a plugin instance.
 *
 * Defined by the plugin developer and may be any structure.
 * \ref vive_plugin_new returns a pointer to it that the engine passes back to
 * the other exported functions without ever dereferencing it.
 */
typedef void* vive_plugin;

/**
 * \brief Creates a plugin instance.
 *
 * User-defined function. The engine calls it to create a new plugin instance,
 * as the first call in the instance lifetime. From within it the plugin may
 * call \ref vive_context::negotiate_encoding to negotiate the audio encoding,
 * \ref vive_context::get_encoding to read it, and
 * \ref vive_context::get_custom_config to read the custom configuration.
 *
 * Calls to it are serialized: two instances are never constructed
 * concurrently (but typically are used and destroyed concurrently).
 *
 * The returned pointer is later passed by the engine to
 * \ref vive_plugin_process_frame, \ref vive_plugin_process_message, and
 * \ref vive_plugin_delete.
 *
 * \param context The context for the new instance. Owned by the engine and
 *        valid until \ref vive_plugin_delete returns; the plugin may store it.
 * \return An opaque pointer to the new plugin instance, or a null pointer on
 *         failure.
 */
VIVE_EXPORT vive_plugin* vive_plugin_new(vive_context* context);

/**
 * \brief Processes an audio frame.
 *
 * User-defined function. The engine calls it to run the plugin over a batch of
 * audio samples, which the plugin reads and updates in place.
 *
 * It runs on the audio processing thread, serialized with the other methods of
 * the same instance, and must be fast and non-blocking.
 *
 * \param plugin The plugin instance returned by \ref vive_plugin_new.
 * \param frame The frame to process. Owned by the engine and valid only for
 *        the duration of the call; the plugin must not retain the pointer.
 */
VIVE_EXPORT void vive_plugin_process_frame(vive_plugin* plugin, vive_frame* frame);

/**
 * \brief Processes an out-of-band message received from the application.
 *
 * User-defined function. The engine calls it to deliver a message to the
 * plugin.
 *
 * It runs on the same single thread as the other methods of the instance and
 * must be fast and non-blocking.
 *
 * \param plugin The plugin instance returned by \ref vive_plugin_new.
 * \param message The message to process. Owned by the engine and valid only
 *        for the duration of the call; the plugin must copy it if it needs to
 *        keep it.
 */
VIVE_EXPORT void vive_plugin_process_message(vive_plugin* plugin, vive_message* message);

/**
 * \brief Deletes a plugin instance.
 *
 * User-defined function. The engine calls it as the last call in the instance
 * lifetime, to destroy the instance and release its resources. From within it
 * the plugin may still call context callbacks such as
 * \ref vive_context::send_message. After this call returns, the plugin pointer
 * and its context must no longer be used.
 *
 * It runs on the same single thread as the other methods of the instance.
 *
 * \param plugin The plugin instance returned by \ref vive_plugin_new.
 */
VIVE_EXPORT void vive_plugin_delete(vive_plugin* plugin);

#ifdef __cplusplus
}
#endif

#endif /* VIVE_PLUGIN_H */
