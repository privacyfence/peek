package Infra {
    doc /* The storage and delivery mechanisms Peek builds on: a database, an object store, a container engine and a mail relay. */

    port def Storage {
        doc /* Saves, opens and deletes the bytes of an uploaded page. */
    }

    port def ContainerRuntime {
        doc /* The container engine operations the backend manager needs. */
    }

    port def Sender {
        doc /* Sends one notification email. */
    }

    part def Database {
        doc /* The embedded SQLite database: its schema, migrations and the persistence of users, pages, grants and comments, including the rules that must always hold such as quotas and the last administrator. */
    }

    part def ObjectStore {
        doc /* Keeps the bytes of uploaded pages, on the local file system or in an S3 compatible store, behind one small storage interface. */
        port storage : Storage;
    }

    part def BackendManager {
        doc /* Runs the optional per-page backend containers: starts them on first use, stops them when idle and limits how many run at once. */
        port runtime : ContainerRuntime;
    }

    part def MailSender {
        doc /* Formats notification emails and delivers them through an SMTP relay. */
        port sender : Sender;
    }

    dependency from Database to Domain::UploadQuota;
}
