package Domain {
    doc /* The upload rules that do not depend on how requests arrive or where data is kept. */

    part def UploadService {
        doc /* Creates, renames and re-versions pages and applies the visibility rules. It checks that the content is HTML, picks the slug, stores the bytes and records the page, and cleans up when a step fails. */
    }

    part def UploadQuota {
        doc /* The quota contract shared by the upload rules, the server and the database, so none of them depends on the others for it. */
    }

    dependency from UploadService to UploadQuota;
    dependency from UploadService to Infra::ObjectStore;
}
