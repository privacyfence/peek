package Server {
    doc /* The server side of Peek: the daemon, its HTTP surface, the web pages it renders and the group lookup it relies on. */

    port def HttpApi {
        doc /* The HTTP surface of the server: the JSON API, the web interface, the health and metrics endpoints and the proxy to page backends. */
    }

    part def Peekd {
        doc /* The peekd daemon. It reads its settings, builds the server with its backends and group lookup, serves requests and shuts down cleanly. */
    }

    part def HttpServer {
        doc /* Routing, authentication, the API handlers, the dashboard workflows, comments, analytics and the proxy that relays page requests to backend containers. */
        port api : HttpApi;
    }

    part def WebUi {
        doc /* Server-rendered templates, view data and the embedded static assets that the dashboard and admin pages use. */
    }

    part def GroupDirectory {
        doc /* Looks up the group membership of a user in the company directory and caches the answers, so access rules can use groups. */
    }

    dependency from Peekd to HttpServer;
    dependency from Peekd to GroupDirectory;
    dependency from Peekd to Infra::BackendManager;
    dependency from HttpServer to WebUi;
    dependency from HttpServer to Infra::Database;
    dependency from HttpServer to Infra::ObjectStore;
    dependency from HttpServer to Infra::BackendManager;
    dependency from HttpServer to Infra::MailSender;
    dependency from HttpServer to Domain::UploadService;
    dependency from HttpServer to Domain::UploadQuota;
}
